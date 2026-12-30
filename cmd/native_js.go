package cmd

import "cwc/utils"

func init() {
	rootCmd.AddCommand(utils.UnavailableCmd("bootstrap", "CWCloud installation on Kubernetes", "it runs kubectl, helm and kind on your computer"))
	rootCmd.AddCommand(utils.UnavailableCmd("login", "Authentificate your self to use the CLI", "you're already authenticated with the account of the console"))
	rootCmd.AddCommand(utils.UnavailableCmd("tui", "Open the interface in the terminal", "it needs the terminal of your computer"))
}
