package crudgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateModelAndCRUD(t *testing.T) {
	appDir := fakeApp(t)
	spec, err := NewSpec("Product", []string{"name:string", "price:float"})
	if err != nil {
		t.Fatal(err)
	}

	if err := GenerateModel(Options{AppDir: appDir, Spec: spec}); err != nil {
		t.Fatalf("GenerateModel returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(appDir, ".gox", "models", "product.json")); err != nil {
		t.Fatalf("expected model metadata: %v", err)
	}

	spec = Spec{Name: "Product", SoftDelete: true}
	if err := GenerateCRUD(Options{AppDir: appDir, Spec: spec}); err != nil {
		t.Fatalf("GenerateCRUD returned error: %v", err)
	}

	for _, path := range []string{
		"internal/modules/products/model.go",
		"internal/modules/products/handler.go",
		"internal/modules/products/permissions.go",
		"internal/modules/products/handler_test.go",
	} {
		if _, err := os.Stat(filepath.Join(appDir, path)); err != nil {
			t.Fatalf("expected generated file %s: %v", path, err)
		}
	}

	router := readFile(t, filepath.Join(appDir, "internal", "app", "router.go"))
	if !strings.Contains(router, "products.RegisterRoutes(authenticated, rbacService") {
		t.Fatalf("expected products routes to be registered:\n%s", router)
	}

	migrate := readFile(t, filepath.Join(appDir, "internal", "database", "migrate.go"))
	if !strings.Contains(migrate, "products.AutoMigrate(db)") {
		t.Fatalf("expected products migration to be registered:\n%s", migrate)
	}
}

func fakeApp(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n")
	writeFile(t, filepath.Join(dir, "internal", "app", "router.go"), `package app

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
	writeFile(t, filepath.Join(dir, "internal", "database", "migrate.go"), `package database

import (
	"gorm.io/gorm"
	// goadminx:migration-imports
)

func Migrate(db *gorm.DB) error {
	// goadminx:migrations
	return nil
}
`)
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(payload)
}
