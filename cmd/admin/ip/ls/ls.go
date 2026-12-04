package ls

import (
	adminClient "cwc/admin"
	"cwc/handlers/admin"
	"cwc/utils"

	"github.com/spf13/cobra"
)

var (
	ip     string
	search string
	banned bool
	userId string
	page   int
	limit  int
	pretty bool = false
)

var LsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List the IP addresses",
	Long: `List the IP addresses seen by the API (most recently seen first), with their geolocation, ban and users.
With --ip, show one address in detail.`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := adminClient.NewClient()
		utils.ExitIfError(err)
		if utils.IsNotBlank(ip) {
			response, err := c.GetIp(ip)
			utils.ExitIfError(err)
			admin.HandleGetIp(response, &pretty)
			return
		}
		filter := adminClient.IpFilter{Search: search, UserId: userId, Page: page, Limit: limit}
		if cmd.Flags().Changed("banned") {
			filter.Banned = &banned
		}
		response, err := c.GetIps(filter)
		utils.ExitIfError(err)
		admin.HandleGetIps(response, &pretty)
	},
}

func init() {
	LsCmd.Flags().StringVarP(&ip, "ip", "i", "", "Show this IP address in detail")
	LsCmd.Flags().StringVarP(&search, "search", "s", "", "Search the IP, country, city, org, ban reason or user email")
	LsCmd.Flags().BoolVarP(&banned, "banned", "b", false, "Only the banned addresses (--banned=false: only the others)")
	LsCmd.Flags().StringVarP(&userId, "user", "u", "", "Only the addresses of this user id")
	LsCmd.Flags().IntVar(&page, "page", 0, "Page number, from 0")
	LsCmd.Flags().IntVarP(&limit, "limit", "l", 50, "Addresses per page (max 200)")
	LsCmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print the output (optional)")
}
