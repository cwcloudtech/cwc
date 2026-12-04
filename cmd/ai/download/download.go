// Package download is "cwc ai download": the files the AI assistant generated
// (its answers link to /v1/ai/downloads/<id>).
package download

import (
	"bytes"
	"cwc/httpcli"
	"cwc/utils"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	id     string
	output string
)

var DownloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download a file the AI assistant generated",
	Long:  `Download a file the AI assistant generated: give its id, or the whole link of its answer (…/v1/ai/downloads/<id>)`,
	Run: func(cmd *cobra.Command, args []string) {
		if i := strings.LastIndex(id, "/downloads/"); i >= 0 {
			id = id[i+len("/downloads/"):]
		}
		body, err := httpcli.HttpRequest(&http.Client{}, "/ai/downloads/"+url.PathEscape(id), "GET", bytes.Buffer{})
		utils.ExitIfError(err)
		defer body.Close()
		out := os.Stdout
		if output != "" && output != "-" {
			f, err := os.Create(output)
			utils.ExitIfError(err)
			defer f.Close()
			out = f
		}
		n, err := io.Copy(out, body)
		utils.ExitIfError(err)
		if out != os.Stdout {
			fmt.Printf("%d bytes written to %s\n", n, output)
		}
	},
}

func init() {
	DownloadCmd.Flags().StringVarP(&id, "id", "i", "", "The download id or link")
	DownloadCmd.Flags().StringVarP(&output, "output", "o", "-", "The file to write (default: stdout)")
	utils.ExitIfError(DownloadCmd.MarkFlagRequired("id"))
}
