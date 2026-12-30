//go:build !js

package tui

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	gotui "github.com/grindlemire/go-tui"
	"golang.org/x/term"
)

func hasTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) // #nosec G115 -- file descriptors
}

func newApp(options ...gotui.AppOption) (*gotui.App, error) { return gotui.NewApp(options...) }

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

// kept is the file of a text, alone in its folder.
type kept string

func (k kept) where() string { return "Your text is in " + string(k) }

func (k kept) forget() { _ = os.RemoveAll(filepath.Dir(string(k))) }

// change writes the text in a file of its own, and reads it once the editor is closed.
func change(e *Edit) ([]byte, kept, error) {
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
		return nil, kept(file), err
	}
	command := editor()
	c := exec.Command(command[0], append(command[1:], file)...) // #nosec G204 G702 -- the editor of the user
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		return nil, kept(file), fmt.Errorf("the editor %s: %w. Set EDITOR to use another one. %s", command[0], err, kept(file).where())
	}
	content, err := os.ReadFile(file) // #nosec G304 -- written above
	return content, kept(file), err
}

// execute runs a command of the CLI, and writes all that it prints in out.
func execute(ctx context.Context, program string, args []string, out io.Writer) error {
	c := exec.CommandContext(ctx, program, args...) // #nosec G204 -- this program
	c.Stdout, c.Stderr = out, out
	return c.Run()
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
