package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/asaje379/gox/internal/crudgen"
)

func TestCreateModelAndCRUDCommands(t *testing.T) {
	appDir := fakeCLIApp(t)
	var out bytes.Buffer

	cmd := NewRootCommand()
	if err := executeForTest(cmd, &out, "create", "model", "Product", "name:string", "price:float", "--app-dir", appDir); err != nil {
		t.Fatalf("create model returned error: %v", err)
	}

	cmd = NewRootCommand()
	if err := executeForTest(cmd, &out, "create", "crud", "Product", "--soft-delete", "--app-dir", appDir); err != nil {
		t.Fatalf("create crud returned error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(appDir, "internal", "modules", "products", "handler.go")); err != nil {
		t.Fatalf("expected generated handler: %v", err)
	}
}

func fakeCLIApp(t *testing.T) string {
	t.Helper()
	appDir := t.TempDir()
	spec, err := crudgen.NewSpec("Placeholder", []string{"name:string"})
	if err != nil {
		t.Fatal(err)
	}
	_ = spec
	writeCLIFile(t, filepath.Join(appDir, "go.mod"), "module example.com/app\n")
	writeCLIFile(t, filepath.Join(appDir, "internal", "app", "router.go"), `package app

import (
	"example.com/app/internal/modules/rbac"
	// goadminx:module-imports
)

func NewRouter() {
	rbacService := rbac.NewService(nil)
	authenticated := "api"
	_ = authenticated
	_ = rbacService
	// goadminx:register-routes
}
`)
	writeCLIFile(t, filepath.Join(appDir, "internal", "database", "migrate.go"), `package database

import (
	"gorm.io/gorm"
	// goadminx:migration-imports
)

func Migrate(db *gorm.DB) error {
	// goadminx:migrations
	return nil
}
`)
	return appDir
}

func writeCLIFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
