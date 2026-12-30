package login

import (
	"cwc/handlers/user"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	registryId string
)

// LoginCmd represents the login command
var LoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log the docker cli in to a particular registry",
	Long: `This command runs docker login with the credentials of a registry.
On AWS the password lasts 12 hours: run this command again to have another one.
To use this command you have to provide the registry ID`,
	Run: func(cmd *cobra.Command, args []string) {
		user.HandleLoginRegistry(&registryId)
	},
}

func init() {
	LoginCmd.Flags().StringVarP(&registryId, "registry", "r", "", "The registry id")

	err := LoginCmd.MarkFlagRequired("registry")
	if nil != err {
		fmt.Println(err)
	}
}
