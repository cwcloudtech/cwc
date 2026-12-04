package ls

import (
	adminClient "cwc/admin"
	"cwc/handlers/admin"
	"cwc/utils"

	"github.com/spf13/cobra"
)

var (
	filter adminClient.AuditFilter
	pretty bool = false
)

var LsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List the audit trail",
	Long:  `List the audit trail, most recent first`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := adminClient.NewClient()
		utils.ExitIfError(err)
		response, err := c.GetAudit(filter)
		utils.ExitIfError(err)
		admin.HandleGetAudit(response, &pretty)
	},
}

func init() {
	LsCmd.Flags().StringVarP(&filter.UserId, "user", "u", "", "Only the entries of this user id")
	LsCmd.Flags().StringVarP(&filter.Action, "action", "a", "", "Only the actions containing this text (e.g. ip.ban)")
	LsCmd.Flags().StringVarP(&filter.Ip, "ip", "i", "", "Only the entries from this IP address")
	LsCmd.Flags().StringVarP(&filter.Search, "search", "s", "", "Search the action, email, path, IP or correlation id")
	LsCmd.Flags().StringVar(&filter.DateFrom, "from", "", "From this date (YYYY-MM-DD)")
	LsCmd.Flags().StringVar(&filter.DateTo, "to", "", "Up to this date included (YYYY-MM-DD)")
	LsCmd.Flags().IntVar(&filter.Page, "page", 0, "Page number, from 0")
	LsCmd.Flags().IntVarP(&filter.Limit, "limit", "l", 50, "Entries per page (max 200)")
	LsCmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
}
