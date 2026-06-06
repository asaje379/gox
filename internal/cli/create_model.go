package cli

import (
	"fmt"
	"os"

	"github.com/asaje379/gox/internal/crudgen"
	"github.com/spf13/cobra"
)

type createModelOptions struct {
	appDir string
}

func newCreateModelCommand() *cobra.Command {
	options := createModelOptions{}

	cmd := &cobra.Command{
		Use:   "model <name> <field:type>...",
		Short: "Generate a GORM model and save model metadata",
		Args:  cobra.MinimumNArgs(2),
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
			if err := crudgen.GenerateModel(crudgen.Options{AppDir: appDir, Spec: spec}); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Created model %s\n", spec.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", "", "Generated app directory, defaults to current directory")
	return cmd
}
