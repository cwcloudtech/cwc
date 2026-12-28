package utils

// GetSystemEditor ends the command: a browser has no text editor to open.
func GetSystemEditor() string {
	ExitIfNeeded("This step opens a text editor, which isn't available in the web cli: install cwc on your computer, or use the console", true)
	return ""
}
