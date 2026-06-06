package cli

import (
	"fmt"

	"github.com/asaje379/gox/internal/importergen"
	"github.com/spf13/cobra"
)

func newCreateImporterCommand() *cobra.Command {
	var appDir string
	var sources []string
	cmd := &cobra.Command{
		Use:   "importer <resource>",
		Short: "Generate an importer extension for a GoAdminX app",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := importergen.Generate(importergen.Options{AppDir: appDir, Name: args[0], Sources: sources}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created importer %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&appDir, "app-dir", ".", "generated app directory")
	cmd.Flags().StringSliceVar(&sources, "source", []string{"csv"}, "supported sources: csv,excel")
	return cmd
}
