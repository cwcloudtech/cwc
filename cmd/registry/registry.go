package registry

import (
	"cwc/cmd/registry/delete"
	"cwc/cmd/registry/login"
	"cwc/cmd/registry/ls"
	"cwc/cmd/registry/renew"

	"github.com/spf13/cobra"
)

// RegistryCmd represents the bucket command
var RegistryCmd = &cobra.Command{
	Use:   "registry",
	Short: "Manage your registries with cwcloud",
	Long: `This command lets you manage your registries with cwcloud.
Several actions are associated with this command such as update a registry, deleting a registry
and listing your available registries`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	RegistryCmd.DisableFlagsInUseLine = true
	RegistryCmd.AddCommand(ls.LsCmd)
	RegistryCmd.AddCommand(login.LoginCmd)
	RegistryCmd.AddCommand(renew.RenewCmd)
	RegistryCmd.AddCommand(delete.DeleteCmd)
}
