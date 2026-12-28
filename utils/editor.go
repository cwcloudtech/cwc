//go:build !js

package utils

import "os"

func GetSystemEditor() string {
	editorCommand := os.Getenv("EDITOR")
	if IsBlank(editorCommand) {
		editorCommand = "vi"
	}

	return editorCommand
}
