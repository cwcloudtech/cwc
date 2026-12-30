// Package tui is the terminal interface of a CLI: tables one goes through as in k9s, with the function keys of
// Midnight Commander. It knows nothing of the CLI: Config has the views and the commands. It's the same package in
// gitness and in cwc: change both. go-tui doesn't compile for the browser, so nothing built there may import it.
package tui

import (
	"context"
	"maps"
	"slices"
	"time"
)

// Scope is where one is: group, project, ref, path...
type Scope map[string]string

// With is a copy of the scope with other values, given as key, value. An empty value takes the key out.
func (s Scope) With(pairs ...string) Scope {
	out := maps.Clone(s)
	if out == nil {
		out = Scope{}
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] == "" {
			delete(out, pairs[i])
		} else {
			out[pairs[i]] = pairs[i+1]
		}
	}
	return out
}

// Row is a line of a table.
type Row struct {
	ID     string
	Cells  []string
	Object any // what the details show
}

// Query is what a view has to load.
type Query struct {
	Scope  Scope
	Search string
	Page   int // from 1
}

// Page is a part of a list.
type Page struct {
	Rows []Row
	More bool
}

// View is a table.
type View struct {
	Name    string
	Aliases []string
	Short   string
	Columns []string
	Needs   []string      // the keys of the scope without which it can't load
	Gives   string        // the key of the scope that opening a row sets
	Spaced  bool          // it works in a space, and without one
	Search  bool          // the server searches: Enter in the filter asks it
	Every   time.Duration // how often it loads again by itself
	Load    func(Query) (Page, error)
	Open    func(Scope, Row) (Step, error) // Enter, the details by default
	Actions []Action
}

// Action is a key of a view.
type Action struct {
	Key    string // a letter
	F      int    // a function key, 0: none
	Label  string
	Always bool // it doesn't need a row
	Fields func(Scope, Row) []Field
	Ask    func(Scope, Row) string // the question before it runs
	Word   func(Scope, Row) string // what has to be typed to accept
	Run    func(Scope, Row, map[string]string) (Step, error)
}

// Step is what follows an action. An empty one changes nothing.
type Step struct {
	View    string // the view to open, in Scope
	Scope   Scope
	Replace bool // instead of the current screen
	Text    *Text
	Edit    *Edit
	Command string // the form of a command of the CLI, as "issue create"
	Message string
	Reload  bool
}

// Text is a page to read.
type Text struct {
	Title string
	Load  func(context.Context) (string, error)
	Every time.Duration
	End   bool // begin at the end, for a log
	// Secrets: the text comes from a command, which may print some. They are hidden until x is pressed.
	Secrets bool
	Values  bool // what is named "value" is a secret too
}

// Edit opens a text in the editor of the user. When it changed, Fields are asked, then Done gets it.
type Edit struct {
	Name    string
	Content []byte
	Fields  []Field
	Done    func(content []byte, values map[string]string) (Step, error)
}

// Field is a question of a form.
type Field struct {
	Name     string
	Value    string
	Default  string // shown, and never sent
	Help     string
	Choices  []string // the arrows go through them
	Bool     bool
	Secret   bool
	Required bool
	arg      bool
	flag     bool
}

// Config is what a CLI gives.
type Config struct {
	Name     string
	Version  string
	Server   string
	User     string
	Admin    bool
	Views    []View
	Home     string
	Space    string                   // the key of the scope which is like a namespace
	Inside   string                   // the view that entering a space shows, when the current one doesn't work in it: Home by default
	Spaces   func() ([]string, error) // those of the keys 1 to 9
	SpaceOf  func(string) string      // the short name of a space, for the header
	Scope    Scope                    // where to begin
	Start    string                   // the view to begin with, Home by default
	Commands []Command
	// Prefill gives the values of the arguments and of the flags of a command, from where one is.
	Prefill func(c Command, view string, scope Scope, row *Row) map[string]string
	Program string // what runs the commands
}

func (c *Config) view(name string) *View {
	for i := range c.Views {
		if v := &c.Views[i]; v.Name == name || slices.Contains(v.Aliases, name) {
			return v
		}
	}
	return nil
}
