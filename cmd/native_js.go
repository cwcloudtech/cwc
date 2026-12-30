package cmd

import "cwc/utils"

func init() {
	rootCmd.AddCommand(utils.UnavailableCmd("bootstrap", "CWCloud installation on Kubernetes", "it runs kubectl, helm and kind on your computer"))
	rootCmd.AddCommand(utils.UnavailableCmd("login", "Authentificate your self to use the CLI", "you're already authenticated with the account of the console"))
}

// absent is the commands which only say why they don't work here.
var absent = []string{"bootstrap", "login", "ai agent"}

// executable is this program: the page runs it.
func executable() (string, error) { return "cwc", nil }
