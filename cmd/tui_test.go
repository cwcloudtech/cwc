//go:build !js

package cmd

import (
	"cwc/tui"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const (
	aMonitor = `{"id":"aa","name":"site-x1y2","hash":"x1y2","type":"http","url":"https://x.io","method":"GET","timeout":30,"body":null,"headers":[{"name":"Authorization","value":"Bearer abc"}],"callbacks":[{"type":"http"}],"check_tls":true,"level":"INFO","user_id":12345678901}`
	projects = `[{"id":12,"name":"shop","instances":[{"id":1},{"id":2}]},{"id":13,"name":"shop","instances":[]}]`
	machines = `[{"id":1,"name":"web","project_id":12},{"id":3,"name":"runner","project_id":13}]`
)

// api answers the routes, and keeps the requests.
func api(t *testing.T, admin bool) (tui.Config, *[]string) {
	t.Helper()
	user := `{"email":"ada@x.io","is_admin":false}`
	if admin {
		user = `{"email":"ada@x.io","is_admin":true}`
	}
	routes := map[string]string{"/v1/user": user, "/v1/project?type=all": projects, "/v1/admin/project": projects,
		"/v1/instance/scw/fr-par": machines, "/v1/admin/instance/scw/fr-par/all": machines, "/v1/monitor/aa": aMonitor, "/v1/admin/monitor/aa": aMonitor}
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		seen = append(seen, strings.TrimSpace(r.Method+" "+r.URL.RequestURI()+" "+string(b)))
		body, ok := routes[r.URL.RequestURI()]
		if !ok && r.Method == "GET" {
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CWC_ENDPOINT", srv.URL)
	t.Setenv("CWC_PROVIDER", "scw")
	t.Setenv("CWC_REGION", "fr-par")
	cfg, err := tuiConfig()
	if err != nil {
		t.Fatal(err)
	}
	seen = nil
	return cfg, &seen
}

func view(t *testing.T, cfg tui.Config, name string) tui.View {
	t.Helper()
	i := slices.IndexFunc(cfg.Views, func(v tui.View) bool { return v.Name == name })
	if i < 0 {
		t.Fatalf("no view %s", name)
	}
	return cfg.Views[i]
}

func do(t *testing.T, v tui.View, key string, r tui.Row, values map[string]string) {
	t.Helper()
	i := slices.IndexFunc(v.Actions, func(a tui.Action) bool { return a.Key == key })
	if i < 0 {
		t.Fatalf("no key %s in %s", key, v.Name)
	}
	if _, err := v.Actions[i].Run(nil, r, values); err != nil {
		t.Fatal(err)
	}
}

// An administrator uses the routes of the administrators everywhere, and a user never does.
func TestTuiRoutes(t *testing.T) {
	for admin, want := range map[bool][]string{
		false: {"GET /v1/instance/scw/fr-par", `PATCH /v1/instance/scw/fr-par/1 {"status":"reboot"}`, `PATCH /v1/instance/scw/fr-par/1 {"status":"poweroff"}`,
			`PATCH /v1/instance/scw/fr-par/1 {"status":"poweron"}`, "DELETE /v1/instance/scw/fr-par/1", "DELETE /v1/project/12", "DELETE /v1/monitor/aa"},
		true: {"GET /v1/admin/instance/scw/fr-par/all", `PATCH /v1/admin/instance/1 {"status":"reboot"}`, `PATCH /v1/admin/instance/1 {"status":"poweroff"}`,
			`PATCH /v1/admin/instance/1 {"status":"poweron"}`, "DELETE /v1/admin/instance/1", "DELETE /v1/admin/project/12", "DELETE /v1/admin/monitor/aa", "POST /v1/admin/instance/refresh/1"},
	} {
		cfg, seen := api(t, admin)
		instances := view(t, cfg, "instances")
		page, err := instances.Load(tui.Query{Scope: tui.Scope{"project": "shop (12)"}})
		if err != nil || len(page.Rows) != 1 || page.Rows[0].ID != "1" {
			t.Fatalf("the instances of the project 12: %+v %v", page.Rows, err)
		}
		for _, k := range []string{"r", "s", "u", "D"} {
			do(t, instances, k, page.Rows[0], nil)
		}
		do(t, view(t, cfg, "projects"), "D", tui.Row{ID: "12"}, nil)
		do(t, view(t, cfg, "monitors"), "D", tui.Row{ID: "aa"}, nil)
		if admin {
			do(t, instances, "f", page.Rows[0], nil)
		}
		if !slices.Equal(*seen, want) {
			t.Errorf("admin %v:\n%s", admin, strings.Join(*seen, "\n"))
		}
		hasUsers := slices.ContainsFunc(cfg.Views, func(v tui.View) bool { return v.Name == "users" })
		hasCommands := slices.ContainsFunc(cfg.Commands, func(c tui.Command) bool { return c.Path[0] == "admin" })
		if hasUsers != admin || hasCommands != admin {
			t.Errorf("admin %v: users %v, admin commands %v", admin, hasUsers, hasCommands)
		}
	}
}

// Two projects with the same name stay apart.
func TestTuiProjects(t *testing.T) {
	cfg, _ := api(t, false)
	if spaces, err := cfg.Spaces(); err != nil || !slices.Equal(spaces, []string{"shop (12)", "shop (13)"}) {
		t.Errorf("%v %v", spaces, err)
	}
	for space, id := range map[string]string{"shop (12)": "12", "a (b) (13)": "13", "12": "12", "": ""} {
		if got := projectId(space); got != id {
			t.Errorf("%q: %q", space, got)
		}
	}
}

// Changing a monitor keeps what the form doesn't show, and what wasn't changed.
func TestTuiMonitor(t *testing.T) {
	cfg, seen := api(t, true)
	monitors := view(t, cfg, "monitors")
	var before any
	_ = json.Unmarshal([]byte(aMonitor), &before)
	i := slices.IndexFunc(monitors.Actions, func(a tui.Action) bool { return a.Key == "e" })
	values := map[string]string{}
	for _, f := range monitors.Actions[i].Fields(nil, tui.Row{ID: "aa", Object: before}) {
		values[f.Name] = f.Value
	}
	if values["name"] != "site" {
		t.Errorf("name: %s", values["name"])
	}
	values["url"], values["timeout"], values["check_tls"] = "https://y.io", "10", "false"
	do(t, monitors, "e", tui.Row{ID: "aa"}, values)
	_, sent, _ := strings.Cut((*seen)[1], " /v1/admin/monitor/aa ")
	want := strings.NewReplacer("x.io", "y.io", "30", "10", "true", "false", "site-x1y2", "site").Replace(aMonitor)
	var got, expected any
	if err := json.Unmarshal([]byte(sent), &got); err != nil {
		t.Fatalf("%v: %v", *seen, err)
	}
	_ = json.Unmarshal([]byte(want), &expected)
	if a, b := tui.Describe(got), tui.Describe(expected); a != b || !strings.Contains(sent, `"user_id":12345678901`) || !strings.Contains(sent, `"body":null`) || !strings.Contains(sent, "Bearer abc") {
		t.Errorf("sent %s", sent)
	}
	values["timeout"] = "soon"
	if _, err := monitors.Actions[i].Run(nil, tui.Row{ID: "aa"}, values); err == nil {
		t.Error("a timeout which isn't a number is accepted")
	}
}

// The command of a line gets its id, a new instance gets the project, and a list stays whole.
func TestTuiPrefill(t *testing.T) {
	row := &tui.Row{ID: "7"}
	scope := tui.Scope{"project": "shop (12)"}
	for _, c := range []struct{ command, view, name, want string }{
		{"instance delete", "instances", "instance", "7"}, {"admin registry transfer", "registries", "registry", "7"}, {"monitor update", "monitors", "id", "7"},
		{"instance create", "projects", "project_id", "12"}, {"instance ls", "instances", "instance", ""}, {"bucket delete", "instances", "bucket", ""},
	} {
		if got := tuiPrefill(tui.Command{Path: strings.Fields(c.command)}, c.view, scope, row)[c.name]; got != c.want {
			t.Errorf("%s in %s: %s is %q", c.command, c.view, c.name, got)
		}
	}
}
