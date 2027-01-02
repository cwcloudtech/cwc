//go:build !js

package cmd

import (
	"cwc/tui"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func downloadFields(_ tui.Scope, r tui.Row) []tui.Field {
	// the names of a bucket may have what a path can't
	name := strings.NewReplacer("/", "_", `\`, "_", ":", "_").Replace(field(r.Object, "name"))
	if strings.Trim(name, ".") == "" {
		name = "file"
	}
	return []tui.Field{{Name: "file", Value: name, Required: true, Help: "Where to save it. A file which exists isn't replaced"}}
}

// download saves what the provider gives at a temporary address, which must not be shown in the errors.
func download(address, file string) (tui.Step, error) {
	res, err := http.Get(address) // #nosec G107 -- given by the API
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return tui.Step{}, fmt.Errorf("the file can't be downloaded: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return tui.Step{}, fmt.Errorf("the file can't be downloaded: the provider answered %s", res.Status)
	}
	path, err := filepath.Abs(file)
	if err != nil {
		return tui.Step{}, err
	}
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 -- chosen by the user
	if err != nil {
		return tui.Step{}, err
	}
	n, err := io.Copy(out, res.Body)
	if e := out.Close(); err == nil {
		err = e
	}
	if err != nil { // a part of a file looks like the whole one
		_ = os.Remove(path)
		return tui.Step{}, fmt.Errorf("the download stopped: %w", err)
	}
	return tui.Step{Message: fmt.Sprintf("%s is saved (%s)", path, size(fmt.Sprint(n)))}, nil
}
