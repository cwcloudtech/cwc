package user

import (
	"cwc/client"
	"cwc/config"
	"cwc/utils"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/olekukonko/tablewriter"
)

func HandleDeleteRegistry(id *string) {
	c, err := client.NewClient()
	utils.ExitIfError(err)

	err = c.DeleteRegistry(*id)
	utils.ExitIfError(err)

	fmt.Printf("Registry %v successfully deleted\n", *id)
}

func HandleRenewRegistry(id *string) {
	c, err := client.NewClient()
	utils.ExitIfError(err)

	err = c.UpdateRegistry(*id)
	utils.ExitIfError(err)

	fmt.Printf("Registry %v successfully updated\n", *id)
}

// HandleLoginRegistry logs the docker cli in. The password goes through the standard
// input: the arguments of a command can be read by the other users of the machine.
func HandleLoginRegistry(id *string) {
	c, err := client.NewClient()
	utils.ExitIfError(err)

	login, err := c.GetRegistryLogin(*id)
	utils.ExitIfError(err)

	cmd := exec.Command("docker", "login", login.Server, "--username", login.Username, "--password-stdin")
	cmd.Stdin = strings.NewReader(login.Password)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	utils.ExitIfError(cmd.Run())

	fmt.Printf("You can push images like %s\n", login.Image)
	if !utils.IsBlank(login.ExpiresAt) {
		fmt.Printf("This login is valid until %s: run this command again afterwards\n", login.ExpiresAt)
	}
}

func HandleGetRegistries(registries *[]client.Registry, pretty *bool) {
	if config.IsPrettyFormatExpected(pretty) {
		displayRegistriesAsTable(*registries)
	} else if config.GetDefaultFormat() == "json" {
		utils.PrintJson(registries)
	} else {
		utils.PrintMultiRow(client.Registry{}, *registries)
	}
}

func HandleGetRegistry(registry *client.Registry, pretty *bool) {
	if config.IsPrettyFormatExpected(pretty) {
		utils.PrintPretty("Registry's informations", *registry)
	} else if config.GetDefaultFormat() == "json" {
		utils.PrintJson(registry)
	} else {
		utils.PrintRow(*registry)
	}
}

func displayRegistriesAsTable(registries []client.Registry) {
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"ID", "Name", "Type", "Endpoint", "Region", "Created at"})

	if len(registries) == 0 {
		fmt.Println("No registry found")
	} else {
		for _, registry := range registries {
			table.Append([]string{
				fmt.Sprintf("%d", registry.Id),
				registry.Name,
				registry.Type,
				registry.Endpoint,
				registry.Region,
				registry.CreatedAt,
			})
		}
		table.Render()
	}
}
