package cli

import (
	"fmt"

	"github.com/asaje379/gox/internal/crudgen"
	"github.com/spf13/cobra"
)

type modifyModelOptions struct {
	appDir string
}

func newModifyModelCommand() *cobra.Command {
	options := modifyModelOptions{}

	cmd := &cobra.Command{
		Use:   "model <name> [field:type...]",
		Short: "Add fields to an existing model",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := crudgen.ModifyModel(crudgen.ModifyOptions{
				AppDir:    options.appDir,
				Name:      args[0],
				FieldArgs: args[1:],
			}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Model %s updated.\n", args[0])
			return nil
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", ".", "Generated application directory")
	return cmd
}

func newModifyCRUDCommand() *cobra.Command {
	options := modifyModelOptions{}

	cmd := &cobra.Command{
		Use:   "crud <name> [field:type...]",
		Short: "Add fields to an existing CRUD module and regenerate",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := crudgen.ModifyCRUD(crudgen.ModifyOptions{
				AppDir:    options.appDir,
				Name:      args[0],
				FieldArgs: args[1:],
			}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "CRUD %s regenerated.\n", args[0])
			return nil
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", ".", "Generated application directory")
	return cmd
}
