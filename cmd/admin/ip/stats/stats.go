package stats

import (
	adminClient "cwc/admin"
	"cwc/handlers/admin"
	"cwc/utils"

	"github.com/spf13/cobra"
)

var pretty bool = false

var StatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Count the IP addresses",
	Long:  `Count the IP addresses: total, banned, seen today and new today`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := adminClient.NewClient()
		utils.ExitIfError(err)
		response, err := c.GetIpStats()
		utils.ExitIfError(err)
		admin.HandleGetIpStats(response, &pretty)
	},
}

func init() {
	StatsCmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
}
