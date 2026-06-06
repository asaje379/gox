package cli

import (
	"fmt"
	"os"

	"github.com/asaje379/gox/internal/appgen"
	"github.com/spf13/cobra"
)

type createAppOptions struct {
	modulePath string
	outputDir  string
	db         string
	orm        string
	web        string
}

func newCreateAppCommand() *cobra.Command {
	options := createAppOptions{}

	cmd := &cobra.Command{
		Use:   "app <name>",
		Short: "Generate a new GoAdminX application",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			outputDir := options.outputDir
			if outputDir == "" {
				wd, err := os.Getwd()
				if err != nil {
					return err
				}
				outputDir = wd
			}

			result, err := appgen.GenerateApp(appgen.Options{
				Name:       args[0],
				ModulePath: options.modulePath,
				OutputDir:  outputDir,
				DB:         options.db,
				ORM:        options.orm,
				Web:        options.web,
			})
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Created GoAdminX app at %s\n", result.AppDir)
			return nil
		},
	}

	cmd.Flags().StringVar(&options.modulePath, "module", "", "Go module path for the generated app")
	cmd.Flags().StringVar(&options.outputDir, "output", "", "Directory where the app folder will be created")
	cmd.Flags().StringVar(&options.db, "db", "postgres", "Database adapter")
	cmd.Flags().StringVar(&options.orm, "orm", "gorm", "ORM adapter")
	cmd.Flags().StringVar(&options.web, "web", "gin", "Web adapter")

	return cmd
}
