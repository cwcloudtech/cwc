package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// The secrets of the commands are hidden in all the formats, and what is around them stays.
func TestHide(t *testing.T) {
	for _, c := range []struct {
		text   string
		values bool
		keeps  string
	}{
		{"{\n\t\"id\": 3,\n\t\"secret_key\": \"SEKRET\",\n\t\"region\": \"fr\"\n}", false, `"region": "fr"`},
		{"[\n  {\n    \"name\": \"Authorization\",\n    \"value\": \"Bearer SEKRET\"\n  },\n  {\n    \"name\": \"Accept\",\n    \"value\": \"text/html\"\n  }\n]", false, "text/html"},
		{"id: 3\nprivate_key: |\n  SEKRET\n  SEKRET\nname: a", false, "name: a"},
		{"Found bucket:\n  ➤ Name: b\n  ➤ SecretKey: SEKRET\n  ➤ Headers: [{Authorization SEKRET}]", false, "Name: b"},
		{"Id\tPassword\tUrl\t\n1\tSEKRET\thttps://x\t\n", false, "https://x"},
		{"+----+--------+\n| ID | TOKEN  |\n+----+--------+\n| 7  | SEKRET |\n+----+--------+", false, "| 7  |"},
		{"+-------+--------+\n| KEY   | VALUE  |\n+-------+--------+\n| token | SEKRET |\n| url   | https://x |\n+-------+--------+", false, "https://x"},
		{"| ID | TOKEN |\n| a | b | SEKRET |", false, "ID"},
		{"| KEY | VALUE  |\n| ENV | SEKRET |", true, "ENV"},
		{"remote: https://bob:SEKRET@git.example.com/a", false, "git.example.com"},
		{"{\"id\": 1, \"token\": \"SEKRET\"}", false, `"id": 1`},
		{"prompt_tokens: 12\ntoken: null\nhas_secret: true", false, "prompt_tokens: 12\ntoken: null\nhas_secret: true"},
	} {
		got := hide(c.text, c.values)
		if strings.Contains(got, "SEKRET") || !strings.Contains(got, c.keeps) {
			t.Errorf("%s\ngives\n%s", c.text, got)
		}
	}
}

// A secret which is given only once can still be read: x shows it, and hides it again.
func TestShowSecrets(t *testing.T) {
	m, _ := start(t, nil)
	text := func(body string, err error) {
		m.follow(Step{Text: &Text{Title: "cmd", Secrets: true, Load: func(context.Context) (string, error) { return body, err }}}, nil)
	}
	text("token: SEKRET", nil)
	if s := shown(m); strings.Contains(s, "SEKRET") || !strings.Contains(m.title(m.top()), "x shows") {
		t.Errorf("%s %s", m.title(m.top()), s)
	}
	press(m, "x")
	if !strings.Contains(shown(m), "SEKRET") {
		t.Error("x didn't show it")
	}
	press(m, "x")
	if strings.Contains(shown(m), "SEKRET") {
		t.Error("x didn't hide it again")
	}
	text("", errors.New("password: SEKRET"))
	if strings.Contains(shown(m), "SEKRET") {
		t.Error("in an error")
	}
}

// Only the commands known to read run without a question: a new one asks until it's in the list.
func TestCommandsAsk(t *testing.T) {
	for _, c := range []struct {
		path string
		asks bool
	}{{"issue ls", false}, {"job log", false}, {"issue create", true}, {"issue close", true}, {"thing invented", true}} {
		m, _ := start(t, func(cfg *Config) {
			cfg.Program = "/usr/bin/true"
			cfg.Commands = []Command{{Path: strings.Fields(c.path), Fields: []Field{{Name: "a", flag: true}}, Danger: !ReadOnly(c.path)}}
		})
		m.follow(Step{Command: c.path}, nil)
		press(m, "enter")
		_, asked := m.panel.(*question)
		if asked != c.asks || asked == (m.top().text != nil) {
			t.Errorf("%s: asks %v, runs %v", c.path, asked, m.top().text != nil)
		}
	}
}
