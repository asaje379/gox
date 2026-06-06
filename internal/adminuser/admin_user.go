package adminuser

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

type Options struct {
	DatabaseURL string
	Email       string
	Password    string
	Name        string
}

func Create(ctx context.Context, options Options) error {
	if options.DatabaseURL == "" {
		return errors.New("database URL is required")
	}
	if options.Email == "" {
		return errors.New("email is required")
	}
	if options.Password == "" {
		return errors.New("password is required")
	}
	if options.Name == "" {
		options.Name = "Administrator"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(options.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	db, err := sql.Open("pgx", options.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	now := time.Now().UTC()
	_, err = db.ExecContext(
		ctx,
		UpsertAdminSQL(),
		randomID(),
		options.Name,
		options.Email,
		string(hash),
		true,
		now,
		now,
	)
	return err
}

func UpsertAdminSQL() string {
	return `
INSERT INTO users (id, name, email, password_hash, is_admin, email_verified_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
ON CONFLICT (email) DO UPDATE SET
	name = EXCLUDED.name,
	password_hash = EXCLUDED.password_hash,
	is_admin = true,
	email_verified_at = EXCLUDED.email_verified_at,
	updated_at = EXCLUDED.updated_at`
}

func randomID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes[:])
}
