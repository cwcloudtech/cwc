package utils

import (
	"fmt"

	"github.com/spf13/cobra"
)

// UnavailableCmd stands for a command which can't run in a browser: whatever its arguments, it says why.
func UnavailableCmd(use string, short string, reason string) *cobra.Command {
	return &cobra.Command{
		Use:                use,
		Short:              short + " (not available in the web cli)",
		DisableFlagParsing: true,
		Run: func(cmd *cobra.Command, _ []string) {
			ExitIfNeeded(fmt.Sprintf("%s isn't available in the web cli: %s", cmd.CommandPath(), reason), true)
		},
	}
}
