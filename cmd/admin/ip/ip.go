package ip

import (
	"cwc/cmd/admin/ip/ban"
	"cwc/cmd/admin/ip/geo"
	"cwc/cmd/admin/ip/ls"
	"cwc/cmd/admin/ip/stats"
	"cwc/cmd/admin/ip/unban"

	"github.com/spf13/cobra"
)

var IpCmd = &cobra.Command{
	Use:   "ip",
	Short: "Manage the IP addresses",
	Long:  `Manage the IP addresses seen by the API: list them with their geolocation and users, ban or unban them`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	IpCmd.DisableFlagsInUseLine = true
	IpCmd.AddCommand(ls.LsCmd)
	IpCmd.AddCommand(stats.StatsCmd)
	IpCmd.AddCommand(ban.BanCmd)
	IpCmd.AddCommand(unban.UnbanCmd)
	IpCmd.AddCommand(geo.GeoCmd)
}
