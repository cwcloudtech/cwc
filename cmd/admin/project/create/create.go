package create

import (
	adminClient "cwc/admin"
	"cwc/handlers/admin"
	"cwc/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	name            string
	host            string
	token           string
	git             string
	namespace       string
	user_email      string
	project_type    string
	repository_type string
	storage         utils.ScionStorage
)

// createCmd represents the create command
var CreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a project with cwcloud",
	Long: `This command lets you create a project with cwcloud.
You have to provide the project name.
You can also provide your Gitlab host and access token and git username to save the project in another Gitlab instance`,
	Run: func(cmd *cobra.Command, args []string) {
		utils.ExitIfError(utils.CheckRepositoryType(repository_type))
		scion_storage, err := storage.Asked(repository_type)
		utils.ExitIfError(err)
		c, err := adminClient.NewClient()
		utils.ExitIfError(err)
		created_project, add_project_err := c.AdminAddProject(user_email, name, host, token, git, namespace, project_type, repository_type, scion_storage)
		utils.ExitIfError(add_project_err)
		admin.HandleAddProject(created_project, &user_email, &name, &host, &token, &git, &namespace)
	},
}

func init() {
	CreateCmd.Flags().StringVarP(&name, "name", "n", "", "The project name")
	CreateCmd.Flags().StringVarP(&host, "host", "l", "", "Gitlab host")
	CreateCmd.Flags().StringVarP(&user_email, "user", "u", "", "user associated with the project")
	CreateCmd.Flags().StringVarP(&token, "token", "t", "", "Gitlab Token")
	CreateCmd.Flags().StringVarP(&git, "git", "g", "", "Git username")
	CreateCmd.Flags().StringVarP(&namespace, "namespace", "s", "", "Gitlab Group ID")
	CreateCmd.Flags().StringVarP(&project_type, "type", "p", "", "Project Type (vm, k8s)")
	CreateCmd.Flags().StringVarP(&repository_type, "repository-type", "r", "git", "Repository type (git, scion). Scion needs a Gitness host")
	CreateCmd.Flags().StringVar(&storage.Type, "storage", "inherited", "Where a scion repository is kept (inherited, disk, s3): inherited from the groups on Gitness, on its disk, or in a bucket")
	CreateCmd.Flags().StringVar(&storage.Endpoint, "s3-endpoint", "", "URL of the S3 API of the bucket (AWS by default)")
	CreateCmd.Flags().StringVar(&storage.Region, "s3-region", "", "Region of the bucket (us-east-1 by default)")
	CreateCmd.Flags().StringVar(&storage.Bucket, "s3-bucket", "", "Name of the bucket, which must exist")
	CreateCmd.Flags().StringVar(&storage.Folder, "s3-folder", "", "Folder in the bucket")
	CreateCmd.Flags().StringVar(&storage.PathStyle, "s3-path-style", "", "Whether the bucket is in the path of the URLs (auto, true, false)")
	CreateCmd.Flags().StringVar(&storage.AccessKey, "s3-access-key", "", "Access key of the bucket")
	CreateCmd.Flags().StringVar(&storage.SecretKey, "s3-secret-key", "", "Secret key of the bucket")

	err := CreateCmd.MarkFlagRequired("name")
	if nil != err {
		fmt.Println(err)
	}

	err = CreateCmd.MarkFlagRequired("user")
	if nil != err {
		fmt.Println(err)
	}
}
