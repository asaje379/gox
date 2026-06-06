package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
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

	router, err := os.ReadFile(filepath.Join(appDir, "internal", "app", "router.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(router), "adminRegistry.Register(products.AdminResource())") {
		t.Fatalf("expected generated admin resource registration, got:\n%s", string(router))
	}

	docs, err := os.ReadFile(filepath.Join(appDir, "internal", "docs", "docs.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(docs), `"/api/products"`) || !strings.Contains(string(docs), `crudCollectionPath("Product")`) {
		t.Fatalf("expected generated CRUD docs, got:\n%s", string(docs))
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
	adminRegistry := registry{}
	adminGroup := "admin"
	_ = authenticated
	_ = rbacService
	_ = adminGroup
	// goadminx:admin-resources
	// goadminx:register-routes
	// goadminx:admin-routes
}

type registry struct{}

func (registry) Register(...any) {}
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
	writeCLIFile(t, filepath.Join(appDir, "internal", "docs", "docs.go"), `package docs

import "github.com/gin-gonic/gin"

func openAPI() gin.H {
	return gin.H{
		"paths": gin.H{
			// goadminx:openapi-paths
		},
	}
}

func crudCollectionPath(string) gin.H {
	return gin.H{}
}

func crudItemPath(string) gin.H {
	return gin.H{}
}

func crudRestorePath(string) gin.H {
	return gin.H{}
}

func crudForceDeletePath(string) gin.H {
	return gin.H{}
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
