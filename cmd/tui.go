package cmd

import (
	"bytes"
	"cwc/config"
	"cwc/httpcli"
	"cwc/tui"
	"cwc/utils"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// tuiCmd opens the interface: the projects, then their instances, and the monitors.
var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Open the interface in the terminal: projects, instances, monitors, buckets...",
	Long: `Open the interface in the terminal, to go through the projects and their instances as in k9s.
? shows the keys, and : opens another list or runs any other command.
With the key of an administrator, it shows what all the users have, and the users.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true
		cfg, err := tuiConfig()
		if err != nil {
			return err
		}
		return tui.Run(cfg)
	},
}

func init() { rootCmd.AddCommand(tuiCmd) }

type object = map[string]any

// call sends a request to the API, and reads its JSON as it is.
func call(method, path string, in any) (any, error) {
	buf := bytes.Buffer{}
	if in != nil {
		if err := json.NewEncoder(&buf).Encode(in); err != nil {
			return nil, err
		}
	}
	body, err := httpcli.HttpRequest(&http.Client{Timeout: 2 * time.Minute}, path, method, buf)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	dec := json.NewDecoder(body)
	dec.UseNumber() // a number is sent back as it came
	var out any
	if err := dec.Decode(&out); err != nil && err != io.EOF {
		return nil, fmt.Errorf("%s: %w", config.GetDefaultEndpoint(), err)
	}
	return out, nil
}

// field reads a.b in an object.
func field(v any, path string) string {
	for _, k := range strings.Split(path, ".") {
		o, _ := v.(object)
		v = o[k]
	}
	switch x := v.(type) {
	case nil:
		return ""
	case []any:
		return strconv.Itoa(len(x)) // how many instances a project has
	}
	return fmt.Sprint(v)
}

// where is the start of the paths: those of the administrators, or those of the user.
type where struct {
	admin            bool
	provider, region string
}

// all is the path of a list of the region.
func (w where) all(kind string) string {
	if w.admin {
		return fmt.Sprintf("/admin/%s/%s/%s/all", kind, url.PathEscape(w.provider), url.PathEscape(w.region))
	}
	return fmt.Sprintf("/%s/%s/%s", kind, url.PathEscape(w.provider), url.PathEscape(w.region))
}

// one is the path of a resource of the region.
func (w where) one(kind, id string) string {
	if w.admin {
		return fmt.Sprintf("/admin/%s/%s", kind, url.PathEscape(id))
	}
	return w.all(kind) + "/" + url.PathEscape(id)
}

func (w where) prefix() string {
	if w.admin {
		return "/admin"
	}
	return ""
}

func tuiConfig() (tui.Config, error) {
	region, provider, err := httpcli.ConfigClient()
	if err != nil {
		return tui.Config{}, fmt.Errorf("%w: set it with cwc configure", err)
	}
	user, err := call("GET", "/user", nil)
	if err != nil {
		return tui.Config{}, fmt.Errorf("%s: %w", config.GetDefaultEndpoint(), err)
	}
	program, err := executable()
	if err != nil {
		return tui.Config{}, err
	}
	admin := field(user, "is_admin") == "true"
	w := where{admin, provider, region}
	skip := func(name string) bool {
		top, _, _ := strings.Cut(name, " ")
		return top == "tui" || name == "ai mcp" || name == "ai web-agent" || top == "admin" && !admin || slices.Contains(absent, name)
	}
	terminal := func(name string) bool { // they ask questions
		top, _, _ := strings.Cut(strings.TrimPrefix(name, "admin "), " ")
		return !tui.ReadOnly(name) && slices.Contains([]string{"configure", "login", "bootstrap", "faas", "iot", "environment"}, top)
	}
	return tui.Config{
		Name: "cwc", Version: cli_version, Server: fmt.Sprintf("%s (%s/%s)", config.GetDefaultEndpoint(), provider, region),
		User: field(user, "email"), Admin: admin,
		Views: tuiViews(w), Home: "projects", Space: "project", Inside: "instances",
		Spaces: func() ([]string, error) {
			page, err := projectPage(w)(tui.Query{Page: 1})
			var names []string
			for _, r := range page.Rows {
				names = append(names, projectSpace(r))
			}
			return names, err
		},
		Commands: tui.Commands(rootCmd, skip, terminal), Prefill: tuiPrefill, Program: program,
	}, nil
}

// projectSpace is a project in the scope: "name (id)", since two users may have the same names.
func projectSpace(r tui.Row) string { return field(r.Object, "name") + " (" + r.ID + ")" }

// projectId is the id of a project of the scope. The id alone works too, as in ":instances 12".
func projectId(space string) string {
	if i := strings.LastIndex(space, "("); i >= 0 {
		return strings.TrimSuffix(space[i+1:], ")")
	}
	return space
}

// tuiPrefill fills the id that a command asks with the line under the cursor, when the command is about it.
func tuiPrefill(c tui.Command, view string, scope tui.Scope, row *tui.Row) map[string]string {
	out := map[string]string{"project_id": projectId(scope["project"])}
	path := c.Path
	if path[0] == "admin" {
		path = path[1:]
	}
	kind := strings.TrimSuffix(view, "s")
	if view == "registries" {
		kind = "registry"
	}
	if row == nil || path[0] != kind || c.Name() != "" && path[len(path)-1] == "ls" {
		return out
	}
	out[kind] = row.ID
	out["id"] = row.ID
	return out
}

// loader reads a list, which comes whole. keep chooses the rows of the scope.
func loader(path string, keep func(tui.Scope, any) bool, columns ...string) func(tui.Query) (tui.Page, error) {
	return func(q tui.Query) (tui.Page, error) {
		out, err := call("GET", path, nil)
		if err != nil {
			return tui.Page{}, err
		}
		list, ok := out.([]any)
		if o, isObject := out.(object); isObject {
			list, ok = o["result"].([]any)
		}
		if !ok && out != nil {
			return tui.Page{}, fmt.Errorf("unexpected answer of %s", path)
		}
		page := tui.Page{}
		for _, item := range list {
			if keep != nil && !keep(q.Scope, item) {
				continue
			}
			r := tui.Row{ID: field(item, "id"), Object: item}
			for _, c := range columns {
				r.Cells = append(r.Cells, field(item, c))
			}
			page.Rows = append(page.Rows, r)
		}
		return page, nil
	}
}

func projectPage(w where) func(tui.Query) (tui.Page, error) {
	path := "/project?type=all"
	if w.admin {
		path = "/admin/project"
	}
	return loader(path, nil, owned(w, "id", "name", "type", "instances", "url", "created_at")...)
}

// owned adds the owner for the administrators, who see what everyone has.
func owned(w where, columns ...string) []string {
	if w.admin {
		return append(columns, "user.email")
	}
	return columns
}

func titles(w where, columns ...string) []string {
	if w.admin {
		return append(columns, "User")
	}
	return columns
}

// request is an action which sends a request about a line.
func request(key string, f int, label, ask, done string, send func(tui.Row) error) tui.Action {
	return tui.Action{Key: key, F: f, Label: label,
		Ask: func(_ tui.Scope, r tui.Row) string { return fmt.Sprintf(ask, field(r.Object, "name")) },
		Run: func(_ tui.Scope, r tui.Row, _ map[string]string) (tui.Step, error) {
			return tui.Step{Message: done, Reload: true}, send(r)
		}}
}

// deletion asks to type the name of what it destroys.
func deletion(kind, name string, path func(id string) string) tui.Action {
	a := request("D", 8, "Delete", "Delete the "+kind+" %s?", "The "+kind+" is deleted", func(r tui.Row) error {
		_, err := call("DELETE", path(r.ID), nil)
		return err
	})
	a.Ask = func(_ tui.Scope, r tui.Row) string {
		return fmt.Sprintf("Delete the %s %s (%s)?", kind, field(r.Object, name), r.ID)
	}
	a.Word = func(_ tui.Scope, r tui.Row) string { return field(r.Object, name) }
	return a
}

// runCommand asks a command of the CLI, the one of the administrators when there's one.
func runCommand(w where, key string, f int, label, name string, always bool) tui.Action {
	if w.admin {
		name = "admin " + name
	}
	return tui.Action{Key: key, F: f, Label: label, Always: always, Run: func(tui.Scope, tui.Row, map[string]string) (tui.Step, error) {
		return tui.Step{Command: name}, nil
	}}
}

func tuiViews(w where) []tui.View {
	power := func(key, label, status, ask, done string) tui.Action {
		return request(key, 0, label, ask, done, func(r tui.Row) error {
			_, err := call("PATCH", w.one("instance", r.ID), object{"status": status})
			return err
		})
	}
	inProject := func(s tui.Scope, item any) bool {
		return s["project"] == "" || field(item, "project_id") == projectId(s["project"])
	}
	instances := tui.View{Name: "instances", Aliases: []string{"instance", "i", "vm"}, Short: "The instances, of all the projects or of one", Spaced: true, Every: 10 * time.Second,
		Columns: titles(w, "ID", "Name", "Status", "Type", "Environment", "Zone", "IP address", "Created"),
		Load:    loader(w.all("instance"), inProject, instanceColumns(w)...),
		Actions: []tui.Action{
			power("r", "Restart", "reboot", "Restart the instance %s?", "The instance restarts"),
			power("s", "Stop", "poweroff", "Stop the instance %s?", "The instance stops"),
			power("u", "Start", "poweron", "Start the instance %s?", "The instance starts"),
			runCommand(w, "n", 7, "New instance", "instance create", true),
			deletion("instance", "name", func(id string) string { return w.one("instance", id) }),
		}}
	if w.admin {
		instances.Actions = append(instances.Actions, request("f", 0, "Refresh from provider", "Read the instance %s again from its provider?", "The instance is refreshed", func(r tui.Row) error {
			_, err := call("POST", "/admin/instance/refresh/"+url.PathEscape(r.ID), nil)
			return err
		}))
	}
	views := []tui.View{
		{Name: "projects", Aliases: []string{"project", "p", "ns"}, Short: "The projects", Gives: "project",
			Columns: titles(w, "ID", "Name", "Type", "Instances", "URL", "Created"), Load: projectPage(w),
			Open: func(s tui.Scope, r tui.Row) (tui.Step, error) {
				return tui.Step{View: "instances", Scope: s.With("project", projectSpace(r))}, nil
			},
			Actions: []tui.Action{runCommand(w, "n", 7, "New project", "project create", true),
				deletion("project", "name", func(id string) string { return w.prefix() + "/project/" + url.PathEscape(id) })}},
		instances,
		{Name: "monitors", Aliases: []string{"monitor", "m"}, Short: "The monitors", Every: 10 * time.Second,
			Columns: []string{"Name", "Status", "Response time", "Family", "Type", "Method", "URL", "Updated"},
			Load:    loader(w.prefix()+"/monitor/all", nil, "name", "status", "response_time", "family", "type", "method", "url", "updated_at"),
			Actions: []tui.Action{
				{Key: "e", F: 4, Label: "Edit", Fields: monitorFields, Ask: func(_ tui.Scope, r tui.Row) string {
					return fmt.Sprintf("Save the monitor %s?", shortName(r.Object))
				}, Run: func(_ tui.Scope, r tui.Row, values map[string]string) (tui.Step, error) {
					return changeMonitor(w, r.ID, values)
				}},
				runCommand(w, "n", 7, "New monitor", "monitor create", true),
				deletion("monitor", "name", func(id string) string { return w.prefix() + "/monitor/" + url.PathEscape(id) }),
			}},
	}
	for _, kind := range []struct{ name, alias, many, content string }{{"bucket", "b", "buckets", "files"}, {"registry", "r", "registries", "images"}} {
		views = append(views, tui.View{Name: kind.many, Aliases: []string{kind.name, kind.alias}, Short: "The " + kind.many, Gives: kind.name, Open: explore(kind.name, kind.content),
			Columns: titles(w, "ID", "Name", "Status", "Type", "Endpoint", "Region", "Created"),
			Load:    loader(w.all(kind.name), nil, owned(w, "id", "name", "status", "type", "endpoint", "region", "created_at")...),
			Actions: []tui.Action{runCommand(w, "e", 4, "Renew the credentials", kind.name+" renew", false),
				deletion(kind.name, "name", func(id string) string { return w.one(kind.name, id) })}})
	}
	views = append(views, exploreViews(w)...)
	views = append(views, tui.View{Name: "environments", Aliases: []string{"environment", "env"}, Short: "The environments that an instance may have",
		Columns: []string{"ID", "Name", "Path", "Description"}, Load: loader(w.prefix()+"/environment/all", nil, "id", "name", "path", "description")})
	if w.admin {
		views = append(views, tui.View{Name: "users", Aliases: []string{"user"}, Short: "The users (administrators)",
			Columns: []string{"ID", "Email", "Company", "Admin", "Confirmed"}, Load: loader("/admin/user/all", nil, "id", "email", "company_name", "is_admin", "confirmed"),
			Actions: []tui.Action{deletion("user", "email", func(id string) string { return "/admin/user/" + url.PathEscape(id) })}})
	}
	return views
}

// instanceColumns: the environment is a name for a user, and an object for an administrator.
func instanceColumns(w where) []string {
	environment := "environment"
	if w.admin {
		environment = "environment.name"
	}
	return owned(w, "id", "name", "status", "type", environment, "zone", "ip_address", "created_at")
}

var monitorSettings = []tui.Field{
	{Name: "name", Required: true, Help: "The name"},
	{Name: "type", Choices: []string{"http", "tcp"}},
	{Name: "url", Required: true, Help: "The URL, or host:port with tcp"},
	{Name: "family", Help: "The family, to gather the monitors"},
	{Name: "method", Choices: []string{"GET", "POST", "PUT"}},
	{Name: "expected_http_code", Help: "The expected codes, as 20*"},
	{Name: "expected_contain", Help: "A text that the answer must have"},
	{Name: "body", Help: "The body of the request"},
	{Name: "timeout", Help: "In seconds"},
	{Name: "username", Help: "Of the basic authentication"},
	{Name: "password", Secret: true, Help: "Of the basic authentication"},
	{Name: "check_tls", Bool: true, Help: "Refuse an invalid certificate"},
	{Name: "level", Choices: []string{"INFO", "DEBUG"}},
}

// shortName is the name of a monitor without the hash that the API adds.
func shortName(monitor any) string {
	return utils.ShortName(field(monitor, "name"), field(monitor, "hash"))
}

func monitorFields(_ tui.Scope, r tui.Row) []tui.Field {
	fields := slices.Clone(monitorSettings)
	for i, f := range fields {
		value := field(r.Object, f.Name)
		switch f.Name {
		case "name":
			value = shortName(r.Object)
		case "type":
			value = strings.ToLower(value)
		case "level":
			value = strings.ToUpper(value)
		}
		fields[i].Value = value
	}
	return fields
}

// changeMonitor sends the monitor as it is now with the values of the form: its headers and its callbacks stay.
func changeMonitor(w where, id string, values map[string]string) (tui.Step, error) {
	path := w.prefix() + "/monitor/" + url.PathEscape(id)
	out, err := call("GET", path, nil)
	if err != nil {
		return tui.Step{}, err
	}
	monitor, ok := out.(object)
	if !ok {
		return tui.Step{}, fmt.Errorf("unexpected answer of %s", path)
	}
	for name, value := range values {
		if value == field(monitor, name) { // what is null stays null
			continue
		}
		switch name {
		case "timeout":
			n, err := strconv.Atoi(value)
			if err != nil {
				return tui.Step{}, fmt.Errorf("timeout: %q isn't a number of seconds", value)
			}
			monitor[name] = n
		case "check_tls":
			monitor[name] = value == "true"
		default:
			monitor[name] = value
		}
	}
	monitor["name"] = utils.ShortName(field(monitor, "name"), field(monitor, "hash")) // the API adds the hash again
	if _, err := call("PUT", path, monitor); err != nil {
		return tui.Step{}, err
	}
	return tui.Step{Message: "The monitor is saved", Reload: true}, nil
}
