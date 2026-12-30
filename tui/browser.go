//go:build js

package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"syscall/js"
	"time"

	gotui "github.com/grindlemire/go-tui"
)

// In a browser, the page is the terminal. It gives the object "terminal" to the worker of the program:
//
//	columns, rows  its size
//	input          set here, called with ("key", name, ctrl, alt, shift), ("text", text), ("click", x, y), ("wheel", by) or ("resize")
//	edit(name, text)          a promise of [text, saved]
//	run(args, write)          runs a command of the CLI: {done: a promise of its exit code, stop()}. write is null to print on the page
func page() js.Value { return js.Global().Get("terminal") }

func hasTerminal() bool { return page().Truthy() }

// events is what the page sends.
var events chan gotui.Event

func newApp(options ...gotui.AppOption) (*gotui.App, error) {
	if events == nil {
		events = make(chan gotui.Event, 1024)
		page().Set("input", js.FuncOf(func(_ js.Value, args []js.Value) any {
			for _, e := range read(args) {
				select {
				case events <- e:
				default: // it doesn't follow
				}
			}
			return nil
		}))
	}
	return gotui.NewAppWithReader(&reader{end: make(chan struct{}), wake: make(chan struct{}, 1)}, append(options, gotui.WithLegacyKeyboard())...)
}

var keys = map[string]gotui.Key{
	"Escape": gotui.KeyEscape, "Enter": gotui.KeyEnter, "Tab": gotui.KeyTab, "Backspace": gotui.KeyBackspace, "Delete": gotui.KeyDelete, "Insert": gotui.KeyInsert,
	"ArrowUp": gotui.KeyUp, "ArrowDown": gotui.KeyDown, "ArrowLeft": gotui.KeyLeft, "ArrowRight": gotui.KeyRight,
	"Home": gotui.KeyHome, "End": gotui.KeyEnd, "PageUp": gotui.KeyPageUp, "PageDown": gotui.KeyPageDown,
	"F1": gotui.KeyF1, "F2": gotui.KeyF2, "F3": gotui.KeyF3, "F4": gotui.KeyF4, "F5": gotui.KeyF5, "F6": gotui.KeyF6,
	"F7": gotui.KeyF7, "F8": gotui.KeyF8, "F9": gotui.KeyF9, "F10": gotui.KeyF10, "F11": gotui.KeyF11, "F12": gotui.KeyF12,
}

func read(args []js.Value) []gotui.Event {
	switch args[0].String() {
	case "key":
		var mod gotui.Modifier
		for i, m := range []gotui.Modifier{gotui.ModCtrl, gotui.ModAlt, gotui.ModShift} {
			if args[2+i].Bool() {
				mod |= m
			}
		}
		name := args[1].String()
		if k, ok := keys[name]; ok {
			return []gotui.Event{gotui.KeyEvent{Key: k, Mod: mod}}
		}
		if r := []rune(name); len(r) == 1 {
			return []gotui.Event{gotui.KeyEvent{Key: gotui.KeyRune, Rune: r[0], Mod: mod}}
		}
	case "text":
		var out []gotui.Event
		for _, r := range args[1].String() {
			out = append(out, gotui.KeyEvent{Key: gotui.KeyRune, Rune: r})
		}
		return out
	case "click":
		return []gotui.Event{gotui.MouseEvent{Button: gotui.MouseLeft, Action: gotui.MousePress, X: args[1].Int(), Y: args[2].Int()}}
	case "wheel":
		button := gotui.MouseWheelDown
		if args[1].Int() < 0 {
			button = gotui.MouseWheelUp
		}
		return []gotui.Event{gotui.MouseEvent{Button: button}}
	case "resize":
		return []gotui.Event{gotui.ResizeEvent{Width: page().Get("columns").Int(), Height: page().Get("rows").Int()}}
	}
	return nil
}

// reader gives the events of the page to an app, until it closes.
type reader struct{ end, wake chan struct{} }

func (r *reader) PollEvent(timeout time.Duration) (gotui.Event, bool) {
	var late <-chan time.Time
	if timeout >= 0 {
		late = time.After(timeout)
	}
	select {
	case <-r.end:
		time.Sleep(time.Millisecond) // there's one thread: the app has to see that it's over
	case e := <-events:
		return e, true
	case <-r.wake:
	case <-late:
	}
	return nil, false
}

func (r *reader) EnableInterrupt() error { return nil }

func (r *reader) Interrupt() error {
	select {
	case r.wake <- struct{}{}:
	default:
	}
	return nil
}

func (r *reader) Close() error {
	select {
	case <-r.end:
	default:
		close(r.end)
	}
	return nil
}

// wait is what a promise gives.
func wait(promise js.Value) (js.Value, error) {
	type answer struct {
		value js.Value
		err   error
	}
	done := make(chan answer, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- answer{value: args[0]}
		return nil
	})
	defer ok.Release()
	bad := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- answer{err: errors.New(args[0].Call("toString").String())}
		return nil
	})
	defer bad.Release()
	promise.Call("then", ok, bad)
	a := <-done
	return a.value, a.err
}

// drafts is the texts which weren't saved, until the end of the interface.
var drafts = map[kept]string{}

// kept is the name of a text and what it was: the same file of another project has another draft.
type kept string

func (k kept) where() string { return "Edit it again to find your text" }

func (k kept) forget() { delete(drafts, k) }

// change opens the editor of the page.
func change(e *Edit) ([]byte, kept, error) {
	k := kept(e.Name + "\x00" + string(e.Content))
	text, ok := drafts[k]
	if !ok {
		text = string(e.Content)
	}
	out, err := wait(page().Call("edit", e.Name, text))
	if err != nil {
		return nil, k, err
	}
	text = out.Index(0).String()
	drafts[k] = text
	if !out.Index(1).Bool() && text != string(e.Content) {
		return nil, k, errors.New("not saved. " + k.where())
	}
	return []byte(text), k, nil
}

// execute asks the page to run a command of the CLI.
func execute(ctx context.Context, _ string, args []string, out io.Writer) error {
	return launch(ctx, args, out)
}

// launch runs a command. Without out, the page prints it below the interface.
func launch(ctx context.Context, args []string, out io.Writer) error {
	list := make([]any, len(args))
	for i, a := range args {
		list[i] = a
	}
	var write any
	if out != nil {
		f := js.FuncOf(func(_ js.Value, args []js.Value) any {
			_, _ = io.WriteString(out, args[0].String())
			return nil
		})
		defer f.Release()
		write = f
	}
	run := page().Call("run", list, write)
	defer context.AfterFunc(ctx, func() { run.Call("stop") })()
	code, err := wait(run.Get("done"))
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case err != nil:
		return err
	case code.Int() != 0:
		return fmt.Errorf("exit status %d", code.Int())
	}
	return nil
}

// inTerminal runs a command as if the interface weren't there. Ctrl+C stops it.
func (m *model) inTerminal(line string, args []string) {
	fmt.Println("$", clean(line))
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	go func() { done <- launch(ctx, args, nil) }()
	for over := false; ; {
		select {
		case err := <-done:
			if err != nil && ctx.Err() == nil {
				m.fail(err)
			}
			fmt.Print("\nPress Enter to go back to the interface ")
			over = true
		case e := <-events:
			k, ok := e.(gotui.KeyEvent)
			switch {
			case !ok:
			case over && (k.Key == gotui.KeyEnter || name(k) == "ctrl+c"):
				fmt.Println()
				return
			case name(k) == "ctrl+c":
				stop()
			}
		}
	}
}
