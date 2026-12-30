//go:build !js

package cmd

import (
	"cwc/cmd/bootstrap"
	"cwc/cmd/login"
	"os"
)

func init() {
	rootCmd.AddCommand(bootstrap.BootstrapCmd)
	rootCmd.AddCommand(login.LoginCmd)
}

// absent is the commands which only say why they don't work here.
var absent []string

// executable is this program.
func executable() (string, error) { return os.Executable() }
