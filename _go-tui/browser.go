//go:build js

package tui

import (
	"syscall/js"
	"time"
)

// What go-tui misses in a browser. web-mod.sh adds this file to its copy of the library: the page gives the size of the
// terminal in the object "terminal", and the keys come with the reader of tui/browser.go.

type rawModeState struct{}

func enableRawMode(int) (*rawModeState, error) { return &rawModeState{}, nil }

func disableRawMode(*rawModeState) error { return nil }

func getTerminalSize(int) (width, height int, err error) {
	t := js.Global().Get("terminal")
	if !t.Truthy() {
		return 80, 24, nil
	}
	return t.Get("columns").Int(), t.Get("rows").Int(), nil
}

func selectWithTimeout(int, time.Duration) (bool, error) { return false, nil }

func selectWithTimeoutAndInterrupt(int, int, time.Duration) (ready, interrupted bool, err error) {
	return false, false, nil
}

// NegotiateKittyKeyboard does nothing: the page gives whole keys.
func (t *ANSITerminal) NegotiateKittyKeyboard() bool { return false }

func (a *App) registerResizeSignal() func() { return func() {} }

func (a *App) registerSuspendSignals() func() { return func() {} }

func (a *App) suspend() {}

// Suspend does nothing: there's no shell under the program.
func (a *App) Suspend() {}
