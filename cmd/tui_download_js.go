package cmd

import "cwc/tui"

func downloadFields(tui.Scope, tui.Row) []tui.Field { return nil }

// download: a page can't read the file of another site. Its address is given in the editor, where it can be copied.
func download(address, _ string) (tui.Step, error) {
	return tui.Step{Edit: &tui.Edit{Name: "Open this address in your browser within 15 minutes", Content: []byte(address),
		Done: func([]byte, map[string]string) (tui.Step, error) { return tui.Step{}, nil }}}, nil
}
