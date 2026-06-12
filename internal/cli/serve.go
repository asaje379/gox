package cli

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

type serveOptions struct {
	appDir string
}

func newServeCommand() *cobra.Command {
	options := serveOptions{}

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the generated application server",
		RunE: func(cmd *cobra.Command, args []string) error {
			appDir := options.appDir
			if appDir == "" {
				appDir = "."
			}
			runCmd := exec.Command("go", "run", "./cmd/server")
			runCmd.Dir = appDir
			runCmd.Stdout = os.Stdout
			runCmd.Stderr = os.Stderr
			runCmd.Stdin = os.Stdin

			fmt.Fprintf(cmd.OutOrStdout(), "Starting server in %s...\n", appDir)
			return runCmd.Run()
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", ".", "Generated application directory")
	return cmd
}
