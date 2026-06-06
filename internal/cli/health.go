package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/asaje379/gox/internal/healthcheck"
	"github.com/spf13/cobra"
)

type healthClient interface {
	Check(context.Context, string) (healthcheck.Result, error)
	Wait(context.Context, string, time.Duration) (healthcheck.Result, error)
}

var newHealthClient = func() healthClient {
	return healthcheck.NewClient(nil)
}

type healthOptions struct {
	addr    string
	wait    bool
	timeout time.Duration
	json    bool
}

func newHealthCommand() *cobra.Command {
	options := healthOptions{}

	cmd := &cobra.Command{
		Use:   "health",
		Short: "Check a generated GoAdminX application",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), options.timeout)
			defer cancel()

			client := newHealthClient()
			var (
				result healthcheck.Result
				err    error
			)
			if options.wait {
				result, err = client.Wait(ctx, options.addr, time.Second)
			} else {
				result, err = client.Check(ctx, options.addr)
			}

			if options.json {
				payload, marshalErr := json.MarshalIndent(result, "", "  ")
				if marshalErr != nil {
					return marshalErr
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
			} else if err == nil {
				fmt.Fprintf(cmd.OutOrStdout(), "Application ready at %s\n", result.BaseURL)
			}

			return err
		},
	}

	cmd.Flags().StringVar(&options.addr, "addr", "http://localhost:8080", "Application base URL")
	cmd.Flags().BoolVar(&options.wait, "wait", false, "Wait until the application is ready")
	cmd.Flags().DurationVar(&options.timeout, "timeout", 30*time.Second, "Maximum time to wait")
	cmd.Flags().BoolVar(&options.json, "json", false, "Print machine-readable JSON")

	return cmd
}
