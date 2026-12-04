package audit

import (
	"cwc/cmd/admin/audit/ls"

	"github.com/spf13/cobra"
)

var AuditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Browse the audit trail",
	Long:  `Browse the audit trail: who did what (every write request, sign-ins, IP bans...), from which IP and when`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	AuditCmd.DisableFlagsInUseLine = true
	AuditCmd.AddCommand(ls.LsCmd)
}
