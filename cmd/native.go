//go:build !js

package cmd

import (
	"cwc/cmd/bootstrap"
	"cwc/cmd/login"
)

func init() {
	rootCmd.AddCommand(bootstrap.BootstrapCmd)
	rootCmd.AddCommand(login.LoginCmd)
	rootCmd.AddCommand(tuiCmd)
}
