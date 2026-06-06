package cli

import (
	"fmt"

	"github.com/asaje379/gox/internal/taskgen"
	"github.com/spf13/cobra"
)

func newCreateTaskCommand() *cobra.Command {
	var appDir string
	cmd := &cobra.Command{
		Use:   "task <name>",
		Short: "Generate an async task for a GoAdminX app",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := taskgen.Generate(taskgen.Options{AppDir: appDir, Name: args[0]}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created task %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&appDir, "app-dir", ".", "generated app directory")
	return cmd
}
