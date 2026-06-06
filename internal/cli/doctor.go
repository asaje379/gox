package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/asaje379/gox/internal/doctor"
	"github.com/spf13/cobra"
)

type doctorOptions struct {
	appDir     string
	scope      string
	fromErrors string
	json       bool
	fix        bool
}

func newDoctorCommand() *cobra.Command {
	options := doctorOptions{}

	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose a generated GoAdminX application",
		RunE: func(cmd *cobra.Command, args []string) error {
			report, err := doctor.Run(cmd.Context(), doctor.Options{
				Root:       options.appDir,
				Scope:      options.scope,
				ErrorsPath: options.fromErrors,
			})
			if err != nil {
				return err
			}

			if options.json {
				payload, err := json.MarshalIndent(report, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
			} else {
				printDoctorReport(cmd, report)
			}

			if options.fix {
				if len(report.Fixes) == 0 {
					fmt.Fprintln(cmd.OutOrStdout(), "No automatic fixes available.")
					return nil
				}
				fmt.Fprintln(cmd.OutOrStdout(), "Proposed diff:")
				fmt.Fprint(cmd.OutOrStdout(), doctor.Diff(report.Fixes))
				fmt.Fprint(cmd.OutOrStdout(), "Apply fixes? [y/N]: ")
				reader := bufio.NewReader(cmd.InOrStdin())
				answer, err := reader.ReadString('\n')
				if err != nil && strings.TrimSpace(answer) == "" {
					return err
				}
				if strings.EqualFold(strings.TrimSpace(answer), "y") || strings.EqualFold(strings.TrimSpace(answer), "yes") {
					if err := doctor.ApplyFixes(report.Context.Root, report.Fixes); err != nil {
						return err
					}
					fmt.Fprintf(cmd.OutOrStdout(), "Applied %d fix(es).\n", len(report.Fixes))
				} else {
					fmt.Fprintln(cmd.OutOrStdout(), "No changes written.")
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", ".", "Generated application directory")
	cmd.Flags().StringVar(&options.scope, "scope", "", "Comma-separated scopes: auth,crud,admin,queue,storage,security")
	cmd.Flags().StringVar(&options.fromErrors, "from-errors", "", "Analyze an error log file; defaults to storage/logs/errors.log when no value is provided")
	cmd.Flags().BoolVar(&options.json, "json", false, "Print machine-readable JSON")
	cmd.Flags().BoolVar(&options.fix, "fix", false, "Show a diff and ask before writing supported fixes")
	cmd.Flag("from-errors").NoOptDefVal = "storage/logs/errors.log"

	return cmd
}

func printDoctorReport(cmd *cobra.Command, report doctor.Report) {
	fmt.Fprintf(cmd.OutOrStdout(), "Doctor report for %s\n", report.Context.Root)
	fmt.Fprintf(cmd.OutOrStdout(), "Module: %s\n", valueOr(report.Context.ModulePath, "unknown"))
	fmt.Fprintf(cmd.OutOrStdout(), "Scopes: %s\n", strings.Join(report.Scopes, ", "))
	fmt.Fprintf(cmd.OutOrStdout(), "Prompt: %s\n", report.Context.PromptVersion)
	if len(report.Context.ErrorSignals) > 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "Error signals: %d\n", len(report.Context.ErrorSignals))
	}
	if len(report.Issues) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No issues found.")
		return
	}
	for _, issue := range report.Issues {
		path := ""
		if issue.Path != "" {
			path = " " + issue.Path
		}
		fmt.Fprintf(cmd.OutOrStdout(), "[%s] %s %s:%s %s\n", issue.Severity, issue.ID, issue.Scope, path, issue.Message)
		fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", issue.Recommendation)
	}
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
