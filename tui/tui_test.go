package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// start makes a model where all is done at once, with two groups, their projects, and what a project has.
func start(t *testing.T, change func(*Config)) (*model, *[]string) {
	t.Helper()
	var asked []string
	projects := []Row{{ID: "team/web", Cells: []string{"team/web"}}, {ID: "team/api", Cells: []string{"team/api"}}, {ID: "ops/infra", Cells: []string{"ops/infra"}}}
	cfg := Config{Name: "cli", Home: "projects", Space: "group", Spaces: func() ([]string, error) { return []string{"ops", "team"}, nil },
		Views: []View{
			{Name: "projects", Aliases: []string{"p"}, Columns: []string{"Path"}, Gives: "project", Spaced: true, Search: true,
				Load: func(q Query) (Page, error) {
					asked = append(asked, "projects "+q.Scope["group"]+" "+q.Search)
					var page Page
					for _, r := range projects {
						if strings.HasPrefix(r.ID, q.Scope["group"]) {
							page.Rows = append(page.Rows, r)
						}
					}
					return page, nil
				},
				Open: func(s Scope, r Row) (Step, error) {
					return Step{View: "files", Scope: s.With("project", r.ID)}, nil
				}},
			{Name: "files", Columns: []string{"Name"}, Needs: []string{"project"},
				Load: func(q Query) (Page, error) {
					asked = append(asked, "files "+q.Scope["project"])
					return Page{Rows: []Row{{ID: "a", Cells: []string{"a"}, Object: map[string]any{"name": "a"}}}}, nil
				},
				Actions: []Action{
					{Key: "x", Label: "Remove", Ask: func(Scope, Row) string { return "Sure?" }, Word: func(_ Scope, r Row) string { return r.ID + "b" },
						Run: func(s Scope, r Row, _ map[string]string) (Step, error) {
							asked = append(asked, "remove "+s["project"]+" "+r.ID)
							return Step{Message: "Removed", Reload: true}, nil
						}},
					{Key: "y", Label: "Ask", Ask: func(Scope, Row) string { return "Sure?" }, Run: func(Scope, Row, map[string]string) (Step, error) {
						asked = append(asked, "yes")
						return Step{}, errors.New("refused \x1b[31mby the server")
					}},
				}},
			{Name: "issues", Columns: []string{"Title"}, Needs: []string{"project"}, Load: func(q Query) (Page, error) {
				asked = append(asked, "issues "+q.Scope["project"])
				return Page{}, nil
			}},
		}}
	if change != nil {
		change(&cfg)
	}
	m := newModel(cfg, func(work func() func()) { work()() })
	m.width, m.height = 100, 30
	return m, &asked
}

func press(m *model, keys ...string) {
	for _, k := range keys {
		m.key(k)
	}
}

func shown(m *model) string {
	var b strings.Builder
	for _, l := range append(m.header(), m.body(m.width-2)...) {
		for _, s := range l {
			b.WriteString(s.text)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// The digits go in a group as in a namespace, 0 goes back to all of them.
func TestSpaces(t *testing.T) {
	m, asked := start(t, nil)
	press(m, "2")
	if s := m.top(); len(s.rows) != 2 || s.scope["group"] != "team" || len(m.pile) != 1 {
		t.Errorf("in the group team: %+v", s.rows)
	}
	press(m, "enter", "1") // the files don't work in a group: its projects are shown
	if s := m.top(); s.view.Name != "projects" || s.scope["group"] != "ops" || s.scope["project"] != "" {
		t.Errorf("from a project to another group: %s %v", s.view.Name, s.scope)
	}
	press(m, "0")
	if len(m.top().rows) != 3 {
		t.Errorf("all the groups: %v", *asked)
	}
	press(m, ":", "p", " ", "o", "p", "s", "enter")
	if s := m.top(); s.scope["group"] != "ops" || len(s.rows) != 1 {
		t.Errorf(":p ops: %v", s.scope)
	}
}

// A view that needs a project asks for one, then opens in it.
func TestNeeds(t *testing.T) {
	m, _ := start(t, nil)
	press(m, ":", "i", "s", "s", "enter")
	if m.top().view.Name != "projects" || !strings.Contains(m.message, "project") {
		t.Fatalf("%s: %s", m.top().view.Name, m.message)
	}
	press(m, "down", "enter")
	if s := m.top(); s.view.Name != "issues" || s.scope["project"] != "team/api" {
		t.Errorf("%s %v", s.view.Name, s.scope)
	}
}

// The filter hides rows here, Enter asks the server, and Esc undoes each of them.
func TestFilter(t *testing.T) {
	m, asked := start(t, nil)
	press(m, "/", "A", "p", "i")
	if r, _ := m.top().row(); r.ID != "team/api" || len(m.top().shown()) != 1 {
		t.Fatalf("filtered: %v", m.top().shown())
	}
	press(m, "enter")
	if last := (*asked)[len(*asked)-1]; last != "projects  Api" {
		t.Errorf("the server was asked %q", last)
	}
	press(m, "esc")
	if last := (*asked)[len(*asked)-1]; last != "projects  " || m.quit {
		t.Errorf("after Esc, the server was asked %q", last)
	}
}

// What can't be undone waits for its name, and an error of the server is said without its escapes.
func TestQuestions(t *testing.T) {
	m, asked := start(t, nil)
	press(m, "enter", "x", "a", "enter")
	if slices.Contains(*asked, "remove team/web a") {
		t.Fatal("removed with half of the word")
	}
	press(m, "b", "enter")
	if !slices.Contains(*asked, "remove team/web a") || m.message != "Removed" {
		t.Errorf("not removed: %v %s", *asked, m.message)
	}
	press(m, "y", "n")
	if slices.Contains(*asked, "yes") {
		t.Error("done without a yes")
	}
	press(m, "y", "y")
	if !slices.Contains(*asked, "yes") || m.message != "refused by the server" || !m.failed {
		t.Errorf("%v %q", *asked, m.message)
	}
}

// The answer of a request which isn't the last one is dropped.
func TestLateAnswer(t *testing.T) {
	var waiting []func()
	m, _ := start(t, nil)
	m.spawn = func(work func() func()) { waiting = append(waiting, work()) }
	press(m, "1", "2")
	waiting[1]()
	waiting[0]()
	if s := m.top(); len(s.rows) != 2 || s.rows[0].ID != "team/web" {
		t.Errorf("%+v", s.rows)
	}
}

func TestSmallScreens(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {10, 5}, {40, 12}, {300, 90}} {
		m, _ := start(t, func(c *Config) {
			c.Commands = []Command{{Path: []string{"do"}, Fields: []Field{{Name: "a"}, {Name: "b", Bool: true}, {Name: "c", Choices: []string{"x"}}}}}
		})
		m.width, m.height = size[0], size[1]
		for _, keys := range [][]string{{"/", "a", "esc"}, {":", "d", "o", "enter", "tab", " ", "tab", "right", "esc"}, {"?", "down", "right", "q"}, {"enter", "f2", "esc", "x", "z", "esc"}} {
			for _, k := range keys {
				m.key(k)
				m.Render(nil)
			}
		}
	}
}

// What comes from others can't act on the terminal, and the secrets aren't shown.
func TestText(t *testing.T) {
	if got := clean("a\x1b[31mb\x1b]0;title\x07c\u202e\td\x00"); got != "abc d" {
		t.Errorf("clean: %q", got)
	}
	if got := split("10%\r100%\r\n\tend\n"); !slices.Equal(got, []string{"100%", "    end"}) {
		t.Errorf("split: %q", got)
	}
	if got := cut("日本語", 4); got != "日… " {
		t.Errorf("cut: %q", got)
	}
	got := Describe(map[string]any{"password": "hunter2", "headers": []any{map[string]any{"name": "Authorization", "value": "Bearer abc"}, map[string]any{"name": "Accept", "value": "text/html"}}})
	if strings.Contains(got, "hunter2") || strings.Contains(got, "abc") || !strings.Contains(got, "text/html") {
		t.Errorf("describe:\n%s", got)
	}
}

// Every command of the CLI is there, with its arguments. A value isn't taken for a flag, and a secret isn't shown.
func TestCommands(t *testing.T) {
	root, issue := &cobra.Command{Use: "cli"}, &cobra.Command{Use: "issue"}
	create := &cobra.Command{Use: "create <title> [flags]", Short: "Create", Run: func(*cobra.Command, []string) {}}
	create.Flags().String("token", "", "")
	create.Flags().Bool("open", true, "")
	create.Flags().String("project", "", "")
	_ = create.MarkFlagRequired("project")
	issue.AddCommand(create, &cobra.Command{Use: "secret", Run: func(*cobra.Command, []string) {}}, &cobra.Command{Use: "delete", Run: func(*cobra.Command, []string) {}})
	root.AddCommand(issue)
	list := Commands(root, func(n string) bool { return n == "issue secret" }, func(string) bool { return false })
	if len(list) != 2 || list[0].Name() != "issue create" || !list[1].Danger {
		t.Fatalf("%+v", list)
	}
	fields := list[0].Fields
	if len(fields) != 4 || !fields[0].Required || !fields[1].Required || fields[1].Name != "project" {
		t.Fatalf("%+v", fields)
	}
	for i, v := range map[string]string{"title": "--help", "project": "1", "token": "abc", "open": "false"} {
		for j := range fields {
			if fields[j].Name == i {
				fields[j].Value = v
			}
		}
	}
	if got := strings.Join(arguments(list[0], fields, false), " "); got != "issue create --project=1 --open=false --token=abc -- --help" {
		t.Errorf("run: %s", got)
	}
	if got := strings.Join(arguments(list[0], fields, true), " "); strings.Contains(got, "abc") {
		t.Errorf("shown: %s", got)
	}
}

// A text which couldn't be saved is kept, and asked again. Once saved, its copy goes.
func TestEdit(t *testing.T) {
	editor := filepath.Join(t.TempDir(), "editor.sh")
	if err := os.WriteFile(editor, []byte("#!/bin/sh\necho more >> \"$1\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", editor)
	t.Setenv("TMPDIR", t.TempDir())
	var saved []string
	m, _ := start(t, nil)
	m.follow(Step{Edit: &Edit{Name: "src/a.go", Content: []byte("one\n"), Fields: []Field{{Name: "branch", Value: "main"}},
		Done: func(b []byte, v map[string]string) (Step, error) {
			saved = append(saved, v["branch"]+" "+string(b))
			if v["branch"] == "main" {
				return Step{}, errors.New("protected")
			}
			return Step{Message: "Saved"}, nil
		}}}, nil)
	m.outside()
	press(m, "enter")
	_, file, _ := strings.Cut(m.message, "Your text is in ")
	if b, err := os.ReadFile(file); err != nil || string(b) != "one\nmore\n" || filepath.Base(file) != "a.go" {
		t.Fatalf("%q: %s %v", m.message, b, err)
	}
	press(m, "2", "enter")
	if !slices.Equal(saved, []string{"main one\nmore\n", "main2 one\nmore\n"}) || m.message != "Saved" {
		t.Errorf("%q %s", saved, m.message)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("the copy is still there: %v", err)
	}
}

// Leaving a page stops what it was running.
func TestLeavingStops(t *testing.T) {
	m, _ := start(t, nil)
	var ctx context.Context
	m.follow(Step{Text: &Text{Title: "log", Load: func(c context.Context) (string, error) { ctx = c; return "a line", nil }}}, nil)
	if !strings.Contains(shown(m), "a line") {
		t.Fatal(shown(m))
	}
	press(m, "q")
	if ctx.Err() == nil {
		t.Error("still running")
	}
}
