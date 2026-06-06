package cli

import (
	"fmt"
	"os"

	"github.com/asaje379/gox/internal/crudgen"
	"github.com/spf13/cobra"
)

type createCRUDOptions struct {
	appDir     string
	admin      bool
	api        bool
	softDelete bool
}

func newCreateCRUDCommand() *cobra.Command {
	options := createCRUDOptions{api: true}

	cmd := &cobra.Command{
		Use:   "crud <name> [field:type]...",
		Short: "Generate repository, service, handlers and routes for a model",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			appDir := options.appDir
			if appDir == "" {
				wd, err := os.Getwd()
				if err != nil {
					return err
				}
				appDir = wd
			}

			spec, err := crudgen.NewSpec(args[0], args[1:])
			if err != nil {
				return err
			}
			spec.SoftDelete = options.softDelete
			if err := crudgen.GenerateCRUD(crudgen.Options{AppDir: appDir, Spec: spec}); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Created CRUD for %s\n", spec.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", "", "Generated app directory, defaults to current directory")
	cmd.Flags().BoolVar(&options.admin, "admin", false, "Generate admin registration stub")
	cmd.Flags().BoolVar(&options.api, "api", true, "Generate API handlers and routes")
	cmd.Flags().BoolVar(&options.softDelete, "soft-delete", false, "Enable GORM soft delete support")
	return cmd
}
