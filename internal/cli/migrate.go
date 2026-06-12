package cli

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/spf13/cobra"
)

type migrateOptions struct {
	appDir      string
	databaseURL string
}

func newMigrateCommand() *cobra.Command {
	options := migrateOptions{}

	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations for a generated application",
		RunE: func(cmd *cobra.Command, args []string) error {
			databaseURL := options.databaseURL
			if databaseURL == "" {
				databaseURL = os.Getenv("DATABASE_URL")
			}
			if databaseURL == "" {
				databaseURL = "postgres://gox:gox@localhost:5432/app?sslmode=disable"
			}

			db, err := gorm.Open(postgres.New(postgres.Config{Conn: must(sql.Open("pgx", databaseURL))}), &gorm.Config{
				Logger: gormlogger.Default.LogMode(gormlogger.Silent),
			})
			if err != nil {
				return fmt.Errorf("database connection: %w", err)
			}

			if err := runMigrations(db); err != nil {
				return fmt.Errorf("migration: %w", err)
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Migrations completed.")
			return nil
		},
	}

	cmd.Flags().StringVar(&options.appDir, "app-dir", ".", "Generated application directory")
	cmd.Flags().StringVar(&options.databaseURL, "database-url", "", "PostgreSQL connection URL")
	return cmd
}

func runMigrations(db *gorm.DB) error {
	type user struct {
		ID              string  `gorm:"primaryKey;size:32"`
		Name            string  `gorm:"not null"`
		Email           string  `gorm:"uniqueIndex;not null"`
		PasswordHash    string  `gorm:"not null"`
		IsAdmin         bool    `gorm:"default:false"`
		EmailVerifiedAt *string `gorm:""`
		CreatedAt       string  `gorm:"autoCreateTime"`
		UpdatedAt       string  `gorm:"autoUpdateTime"`
	}

	type refreshToken struct {
		ID        string  `gorm:"primaryKey;size:32"`
		UserID    string  `gorm:"index;not null"`
		TokenHash string  `gorm:"uniqueIndex;not null"`
		ExpiresAt string  `gorm:"not null"`
		RevokedAt *string `gorm:""`
		CreatedAt string  `gorm:"autoCreateTime"`
	}

	type passwordReset struct {
		ID        string  `gorm:"primaryKey;size:32"`
		UserID    string  `gorm:"index;not null"`
		TokenHash string  `gorm:"uniqueIndex;not null"`
		ExpiresAt string  `gorm:"not null"`
		UsedAt    *string `gorm:""`
		CreatedAt string  `gorm:"autoCreateTime"`
	}

	type emailVerification struct {
		ID        string  `gorm:"primaryKey;size:32"`
		UserID    string  `gorm:"index;not null"`
		TokenHash string  `gorm:"uniqueIndex;not null"`
		ExpiresAt string  `gorm:"not null"`
		UsedAt    *string `gorm:""`
		CreatedAt string  `gorm:"autoCreateTime"`
	}

	type group struct {
		ID          string `gorm:"primaryKey;size:64"`
		Name        string `gorm:"uniqueIndex;not null"`
		Description string
		CreatedAt   string `gorm:"autoCreateTime"`
		UpdatedAt   string `gorm:"autoUpdateTime"`
	}

	type permission struct {
		ID          string `gorm:"primaryKey;size:96"`
		Code        string `gorm:"uniqueIndex;not null"`
		Description string
		CreatedAt   string `gorm:"autoCreateTime"`
		UpdatedAt   string `gorm:"autoUpdateTime"`
	}

	type userGroup struct {
		UserID    string `gorm:"primaryKey;size:32"`
		GroupID   string `gorm:"primaryKey;size:64"`
		CreatedAt string `gorm:"autoCreateTime"`
	}

	type groupPermission struct {
		GroupID      string `gorm:"primaryKey;size:64"`
		PermissionID string `gorm:"primaryKey;size:96"`
		CreatedAt    string `gorm:"autoCreateTime"`
	}

	type job struct {
		ID         string  `gorm:"primaryKey;size:32"`
		Name       string  `gorm:"index;not null"`
		Payload    string  `gorm:"type:text"`
		Status     string  `gorm:"default:pending;index"`
		Retries    int     `gorm:"default:0"`
		MaxRetries int     `gorm:"default:3"`
		Error      string  `gorm:"type:text"`
		StartedAt  *string `gorm:""`
		FinishedAt *string `gorm:""`
		CreatedAt  string  `gorm:"autoCreateTime"`
		UpdatedAt  string  `gorm:"autoUpdateTime"`
	}

	type fileRecord struct {
		ID         string `gorm:"primaryKey;size:32"`
		Name       string `gorm:"not null"`
		Path       string `gorm:"not null"`
		Size       int64
		MimeType   string
		Visibility string `gorm:"default:private"`
		CreatedAt  string `gorm:"autoCreateTime"`
		UpdatedAt  string `gorm:"autoUpdateTime"`
		DeletedAt  *string `gorm:"index"`
	}

	type errorLog struct {
		ID        string `gorm:"primaryKey;size:32"`
		Route     string
		Method    string
		Status    int
		Message   string `gorm:"type:text"`
		StackTrace string `gorm:"type:text"`
		RequestID string
		UserID    string
		CreatedAt string `gorm:"autoCreateTime"`
	}

	return db.AutoMigrate(
		&user{},
		&refreshToken{},
		&passwordReset{},
		&emailVerification{},
		&group{},
		&permission{},
		&userGroup{},
		&groupPermission{},
		&job{},
		&fileRecord{},
		&errorLog{},
	)
}

func must(conn *sql.DB, err error) *sql.DB {
	if err != nil {
		panic(err)
	}
	return conn
}
