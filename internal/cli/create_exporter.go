package cli

import (
	"fmt"

	"github.com/asaje379/gox/internal/exportergen"
	"github.com/spf13/cobra"
)

func newCreateExporterCommand() *cobra.Command {
	var appDir string
	var formats []string
	cmd := &cobra.Command{
		Use:   "exporter <resource>",
		Short: "Generate an exporter extension for a GoAdminX app",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := exportergen.Generate(exportergen.Options{AppDir: appDir, Name: args[0], Formats: formats}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created exporter %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&appDir, "app-dir", ".", "generated app directory")
	cmd.Flags().StringSliceVar(&formats, "format", []string{"csv"}, "supported formats: csv,excel,pdf")
	return cmd
}
