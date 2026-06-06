package cli

import (
	"fmt"

	"github.com/asaje379/gox/internal/webui"
	"github.com/spf13/cobra"
)

type webOptions struct {
	addr string
}

func newWebCommand() *cobra.Command {
	options := webOptions{}

	cmd := &cobra.Command{
		Use:   "web",
		Short: "Run the local GoAdminX web command builder",
		RunE: func(cmd *cobra.Command, args []string) error {
			server := webui.NewServer(webui.DefaultSchema(), webui.NewExecRunner(""))
			return server.Serve(cmd.Context(), options.addr, func(url string) {
				fmt.Fprintf(cmd.OutOrStdout(), "GoAdminX web UI running at %s\n", url)
			})
		},
	}

	cmd.Flags().StringVar(&options.addr, "addr", "127.0.0.1:8088", "Local web UI address")
	return cmd
}
