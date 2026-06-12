package cli

import (
	"io"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.0-dev"

// NewRootCommand builds the root command without executing it, which keeps the CLI testable.
func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "gox",
		Short:         "Generate production-ready Go admin backends",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.SetOut(os.Stdout)
	cmd.SetErr(os.Stderr)
	cmd.AddCommand(newCreateCommand())
	cmd.AddCommand(newModifyCommand())
	cmd.AddCommand(newDeleteCommand())
	cmd.AddCommand(newServeCommand())
	cmd.AddCommand(newMigrateCommand())
	cmd.AddCommand(newDoctorCommand())
	cmd.AddCommand(newHealthCommand())
	cmd.AddCommand(newWebCommand())

	return cmd
}

func newCreateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create GoAdminX projects and resources",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newCreateAppCommand())
	cmd.AddCommand(newCreateAdminUserCommand())
	cmd.AddCommand(newCreateModelCommand())
	cmd.AddCommand(newCreateCRUDCommand())
	cmd.AddCommand(newCreateTaskCommand())
	cmd.AddCommand(newCreateImporterCommand())
	cmd.AddCommand(newCreateExporterCommand())

	return cmd
}

func executeForTest(cmd *cobra.Command, out io.Writer, args ...string) error {
	cmd.SetOut(out)
	cmd.SetErr(out)
	cmd.SetArgs(args)
	return cmd.Execute()
}
