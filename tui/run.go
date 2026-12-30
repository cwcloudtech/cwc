package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	gotui "github.com/grindlemire/go-tui"
	"golang.org/x/term"
)

const maxOutput = 8 << 20 // of a command

// Run shows the interface until the user leaves it.
func Run(cfg Config) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) { // #nosec G115 -- file descriptors
		return errors.New("the interface needs a terminal")
	}
	done := make(chan func(), 64)
	m := newModel(cfg, func(work func() func()) {
		go func() { done <- work() }()
	})
	for !m.quit {
		if err := show(m, done); err != nil {
			return err
		}
		if run := m.outside; run != nil { // the terminal is as it was: the editor, or a command, gets it
			m.outside = nil
			run()
		}
	}
	for len(m.pile) > 0 { // stop the commands which still run
		m.drop()
	}
	return nil
}

// show runs the interface until it closes, or until something else needs the terminal.
func show(m *model, done <-chan func()) error {
	app, err := gotui.NewApp(gotui.WithRootComponent(m))
	if err != nil {
		return err
	}
	defer app.Close()
	if err := app.Open(); err != nil {
		return err
	}
	second := time.NewTicker(time.Second)
	defer second.Stop()
	for !m.quit && m.outside == nil {
		select {
		case e := <-app.Events():
			app.Dispatch(e)
		case f := <-done:
			f()
		case <-second.C:
			m.tick()
		case <-app.StopCh(): // a signal
			m.quit = true
			return nil
		}
		app.MarkDirty()
		app.Render()
	}
	return nil
}

// editor is the command of $VISUAL or $EDITOR, which may have arguments.
func editor() []string {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if e := strings.Fields(os.Getenv(name)); len(e) > 0 {
			return e
		}
	}
	if runtime.GOOS == "windows" {
		return []string{"notepad"}
	}
	return []string{"vi"}
}

// edit opens a text in the editor, then asks what to do with it.
func (m *model) edit(e *Edit) {
	m.outside = func() {
		content, file, err := change(e)
		dir := filepath.Dir(file)
		switch {
		case err != nil:
			m.fail(err)
			return
		case bytes.Equal(content, e.Content):
			_ = os.RemoveAll(dir)
			m.say("No change")
			return
		}
		var ask func(fields []Field)
		ask = func(fields []Field) {
			m.panel = &form{title: "Save " + e.Name, fields: fields,
				cancel: func(m *model) { m.say("Not saved. Your text is in " + file) },
				done: func(f []Field) {
					from := m.top()
					m.busy++
					m.spawn(func() func() {
						step, err := e.Done(content, values(f))
						return func() {
							m.busy--
							if err != nil { // the text isn't lost: another branch may take it
								if m.panel == nil && m.top() == from {
									ask(f)
								}
								m.fail(fmt.Errorf("%w. Your text is in %s", err, file))
								return
							}
							_ = os.RemoveAll(dir)
							if m.top() != from {
								step = Step{Message: step.Message}
							}
							m.follow(step, nil)
						}
					})
				}}
		}
		ask(e.Fields)
	}
}

// change writes the text in a file of its own, and reads it once the editor is closed.
func change(e *Edit) ([]byte, string, error) {
	dir, err := os.MkdirTemp("", "tui-")
	if err != nil {
		return nil, "", err
	}
	base := path.Base(strings.ReplaceAll(e.Name, `\`, "/")) // its extension gives the colours
	if base == "." || base == ".." || base == "/" {
		base = "file"
	}
	file := filepath.Join(dir, base)
	if err := os.WriteFile(file, e.Content, 0o600); err != nil {
		return nil, file, err
	}
	command := editor()
	c := exec.Command(command[0], append(command[1:], file)...) // #nosec G204 G702 -- the editor of the user
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		return nil, file, fmt.Errorf("the editor %s: %w. Set EDITOR to use another one. Your text is in %s", command[0], err, file)
	}
	content, err := os.ReadFile(file) // #nosec G304 -- written above
	return content, file, err
}

// command asks the arguments of a command of the CLI, then runs it.
func (m *model) command(c Command) {
	s := m.top()
	fields := append([]Field(nil), c.Fields...)
	if m.cfg.Prefill != nil {
		var row *Row
		if r, ok := s.row(); ok {
			row = &r
		}
		view := ""
		if s.view != nil {
			view = s.view.Name
		}
		known := m.cfg.Prefill(c, view, s.scope, row)
		for i := range fields {
			if v := known[fields[i].Name]; v != "" {
				fields[i].Value = v
			}
		}
	}
	run := func(fields []Field) {
		line := m.cfg.Name + " " + strings.Join(arguments(c, fields, true), " ")
		args := arguments(c, fields, false)
		if c.Terminal || endless(fields) {
			m.outside = func() { m.inTerminal(line, args) }
			return
		}
		if s.view != nil {
			s.loaded = time.Time{} // it may change the table: going back loads it again
		}
		m.push(&screen{scope: s.scope, text: &Text{Title: line, Secrets: true, Values: holders.MatchString(c.Name()), Load: func(ctx context.Context) (string, error) { return m.output(ctx, args) }}}, false)
	}
	send := func(f []Field) {
		if !c.Danger {
			run(f)
			return
		}
		m.panel = &question{text: "Run " + clean(m.cfg.Name+" "+strings.Join(arguments(c, f, true), " ")) + "?", yes: func() { run(f) }}
	}
	if len(fields) == 0 {
		send(nil)
		return
	}
	m.panel = &form{title: m.cfg.Name + " " + c.Name() + ": " + c.Short, fields: fields, done: send}
}

// limited keeps the start of an output.
type limited struct{ bytes.Buffer }

func (l *limited) Write(b []byte) (int, error) {
	if room := maxOutput - l.Len(); room > 0 {
		_, _ = l.Buffer.Write(b[:min(len(b), room)])
	}
	return len(b), nil
}

// output is what a command prints. It has no terminal: it can't ask anything.
func (m *model) output(ctx context.Context, args []string) (string, error) {
	c := exec.CommandContext(ctx, m.cfg.Program, args...) // #nosec G204 -- this program
	var out limited
	c.Stdout, c.Stderr = &out, &out
	err := c.Run()
	text := out.String()
	if err != nil && strings.TrimSpace(text) != "" {
		return "", errors.New(strings.TrimSpace(text))
	}
	if strings.TrimSpace(text) == "" {
		text = "Done"
	}
	return text, err
}

// inTerminal runs a command as if the interface weren't there.
func (m *model) inTerminal(line string, args []string) {
	fmt.Println("$", clean(line))
	c := exec.Command(m.cfg.Program, args...) // #nosec G204 -- this program
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := c.Run()
	if err != nil {
		m.fail(err)
	}
	fmt.Print("\nPress Enter to go back to the interface ")
	_, _ = fmt.Scanln()
}
