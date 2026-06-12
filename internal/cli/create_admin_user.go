package cli

import (
	"context"
	"fmt"
	"os"
	"syscall"

	"github.com/asaje379/gox/internal/adminuser"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type createAdminUserOptions struct {
	databaseURL string
	email       string
	password    string
	name        string
}

func newCreateAdminUserCommand() *cobra.Command {
	options := createAdminUserOptions{}

	cmd := &cobra.Command{
		Use:   "admin-user",
		Short: "Create or update a generated app super user",
		RunE: func(cmd *cobra.Command, args []string) error {
			databaseURL := options.databaseURL
			if databaseURL == "" {
				databaseURL = os.Getenv("DATABASE_URL")
			}

			password := options.password
			if password == "" {
				fmt.Fprint(cmd.OutOrStdout(), "Password: ")
				bytes, err := term.ReadPassword(int(syscall.Stdin))
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout())
				password = string(bytes)
			}

			if err := adminuser.Create(context.Background(), adminuser.Options{
				DatabaseURL: databaseURL,
				Email:       options.email,
				Password:    password,
				Name:        options.name,
			}); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Admin user %s is ready\n", options.email)
			return nil
		},
	}

	cmd.Flags().StringVar(&options.databaseURL, "database-url", "", "Generated app PostgreSQL URL, defaults to DATABASE_URL")
	cmd.Flags().StringVar(&options.email, "email", "", "Admin email")
	cmd.Flags().StringVar(&options.password, "password", "", "Admin password (prompts if empty)")
	cmd.Flags().StringVar(&options.name, "name", "Administrator", "Admin display name")
	_ = cmd.MarkFlagRequired("email")

	return cmd
}
