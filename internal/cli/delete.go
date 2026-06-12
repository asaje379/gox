package cli

import (
	"fmt"

	"github.com/asaje379/gox/internal/crudgen"
	"github.com/spf13/cobra"
)

type deleteOptions struct {
	appDir string
}

func newDeleteModelCommand() *cobra.Command {
	options := deleteOptions{}

	cmd := &cobra.Command{
		Use:   "model <name>",
		Short: "Remove a generated model",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := crudgen.DeleteModel(options.appDir, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Model %s removed.\n", args[0])
			return nil
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", ".", "Generated application directory")
	return cmd
}

func newDeleteCRUDCommand() *cobra.Command {
	options := deleteOptions{}

	cmd := &cobra.Command{
		Use:   "crud <name>",
		Short: "Remove a generated CRUD module",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := crudgen.DeleteCRUD(options.appDir, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "CRUD %s removed.\n", args[0])
			return nil
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", ".", "Generated application directory")
	return cmd
}

func newDeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Remove generated resources",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newDeleteModelCommand())
	cmd.AddCommand(newDeleteCRUDCommand())
	return cmd
}

func newModifyCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "modify",
		Short: "Modify generated resources",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newModifyModelCommand())
	cmd.AddCommand(newModifyCRUDCommand())
	return cmd
}
