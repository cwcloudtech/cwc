package tui

import (
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Command is a command of the CLI.
type Command struct {
	Path     []string
	Short    string
	Fields   []Field
	Danger   bool // it changes something: it's asked twice
	Terminal bool // it talks with the user, or it never ends: it gets the whole terminal
}

// Name is the command without its program.
func (c Command) Name() string { return strings.Join(c.Path, " ") }

var argument = regexp.MustCompile(`(<[^>]+>|\[[^\]]+\])`)

// reads is the commands which change nothing. All the others are asked twice.
var reads = []string{"ls", "list", "get", "show", "log", "diff", "changes", "commits", "contributors", "count", "jobs", "issues", "epics",
	"notes", "mine", "projects", "memberships", "group", "project", "watch", "version", "me", "status", "blame", "cat", "labels", "conflicts",
	"summary", "search", "details", "history", "tools", "shares", "shared", "languages", "kinds", "keys", "geo", "stats"}

// ReadOnly tells if a command changes nothing, from its last word.
func ReadOnly(path string) bool {
	return slices.Contains(reads, path[strings.LastIndex(path, " ")+1:])
}

// Commands is all the commands under root that skip doesn't refuse. terminal tells which ones need the terminal.
func Commands(root *cobra.Command, skip, terminal func(path string) bool) []Command {
	var out []Command
	var walk func(*cobra.Command, []string)
	walk = func(cmd *cobra.Command, path []string) {
		for _, c := range cmd.Commands() {
			p := append(slices.Clone(path), c.Name())
			name := strings.Join(p, " ")
			if c.Hidden || c.Name() == "help" || c.Name() == "completion" || skip(name) {
				continue
			}
			if c.HasSubCommands() {
				walk(c, p)
				continue
			}
			if c.Runnable() {
				out = append(out, Command{Path: p, Short: strings.TrimSpace(c.Short), Fields: fieldsOf(c),
					Danger: !ReadOnly(name), Terminal: terminal(name)})
			}
		}
	}
	walk(root, nil)
	return out
}

func fieldsOf(c *cobra.Command) []Field {
	values := holders.MatchString(c.CommandPath())
	var out, optional []Field
	_, args, _ := strings.Cut(c.Use, " ")
	for _, a := range argument.FindAllString(args, -1) {
		if name := a[1 : len(a)-1]; name != "flags" {
			out = append(out, Field{Name: name, Required: a[0] == '<', Secret: isSecret(name, values), arg: true})
		}
	}
	c.NonInheritedFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" || f.Name == "version" {
			return
		}
		field := Field{Name: f.Name, Help: f.Usage, Bool: f.Value.Type() == "bool", Secret: isSecret(f.Name, values), flag: true}
		if f.DefValue != "" && f.DefValue != "[]" && f.DefValue != "0" {
			field.Default = f.DefValue
		}
		if field.Bool {
			field.Value = f.DefValue
		}
		if len(f.Annotations[cobra.BashCompOneRequiredFlag]) > 0 {
			field.Required = true
			out = append(out, field)
		} else {
			optional = append(optional, field)
		}
	})
	return append(out, optional...)
}

// arguments is the command line of a command. shown hides the secrets.
func arguments(c Command, fields []Field, shown bool) []string {
	out := slices.Clone(c.Path)
	var args []string
	for _, f := range fields {
		value := f.Value
		if f.Secret && shown && value != "" {
			value = "*******"
		}
		switch {
		case f.arg && value != "":
			args = append(args, value)
		case f.flag && f.Bool && value != f.Default && !(value == "false" && f.Default == ""), f.flag && !f.Bool && value != "":
			out = append(out, "--"+f.Name+"="+value)
		}
	}
	if len(args) > 0 { // a value which starts with a dash isn't a flag
		out = append(append(out, "--"), args...)
	}
	return out
}

// endless tells if the flags make a command follow something, or ask questions.
func endless(fields []Field) bool {
	return slices.ContainsFunc(fields, func(f Field) bool {
		return f.Bool && f.Value == "true" && (f.Name == "follow" || f.Name == "interactive")
	})
}

// fuzzy tells how well a text has the letters of what is typed, in order: 0 is no match, the biggest is the best.
func fuzzy(typed, text string) int {
	typed, text = strings.ToLower(typed), strings.ToLower(text)
	switch {
	case typed == "":
		return 1
	case typed == text:
		return 1000
	case strings.HasPrefix(text, typed):
		return 900 - min(len(text), 300)
	case strings.Contains(text, typed):
		return 600 - min(len(text), 300)
	}
	rest, score := []rune(typed), 200
	last := -1
	for i, r := range []rune(text) {
		if len(rest) > 0 && r == rest[0] {
			if last >= 0 {
				score -= min(i-last-1, 20)
			}
			last, rest = i, rest[1:]
		}
	}
	if len(rest) > 0 {
		return 0
	}
	return max(score, 1)
}
