package appgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateAppCreatesExpectedStructure(t *testing.T) {
	result, err := GenerateApp(Options{
		Name:       "billing",
		ModulePath: "example.com/billing",
		OutputDir:  t.TempDir(),
		DB:         "postgres",
		ORM:        "gorm",
		Web:        "gin",
	})
	if err != nil {
		t.Fatalf("GenerateApp returned error: %v", err)
	}

	for _, path := range []string{
		"go.mod",
		"cmd/server/main.go",
		"cmd/worker/main.go",
		"internal/app/router.go",
		"internal/admin/admin.go",
		"internal/admin/admin_test.go",
		"internal/cache/cache.go",
		"internal/config/config.go",
		"internal/config/config_test.go",
		"internal/database/db.go",
		"internal/database/db_test.go",
		"internal/database/migrate.go",
		"internal/docs/docs.go",
		"internal/health/checks.go",
		"internal/health/handler.go",
		"internal/health/registry.go",
		"internal/middleware/auth.go",
		"internal/middleware/cors.go",
		"internal/middleware/rate_limit.go",
		"internal/middleware/rbac.go",
		"internal/middleware/recovery.go",
		"internal/middleware/request_id.go",
		"internal/middleware/security_headers.go",
		"internal/modules/auth/models.go",
		"internal/modules/auth/service.go",
		"internal/modules/auth/handler.go",
		"internal/modules/errorlog/models.go",
		"internal/modules/exports/models.go",
		"internal/modules/exports/service.go",
		"internal/modules/files/models.go",
		"internal/modules/files/service.go",
		"internal/modules/files/storage.go",
		"internal/modules/imports/models.go",
		"internal/modules/imports/service.go",
		"internal/modules/rbac/models.go",
		"internal/modules/rbac/permissions.go",
		"internal/modules/rbac/service.go",
		"internal/queue/queue.go",
		"internal/queue/repository.go",
		"internal/realtime/hub.go",
		"internal/realtime/token.go",
		"internal/retention/retention.go",
		"internal/shared/list_query.go",
		"internal/tasks/cleanup_retention/task.go",
		"internal/shared/response.go",
		"deployments/Dockerfile",
		"deployments/docker-compose.yml",
		".env.example",
		"Makefile",
		"README.md",
	} {
		if _, err := os.Stat(filepath.Join(result.AppDir, path)); err != nil {
			t.Fatalf("expected generated file %s: %v", path, err)
		}
	}

	goMod, err := os.ReadFile(filepath.Join(result.AppDir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(goMod), "module example.com/billing") {
		t.Fatalf("generated go.mod did not contain module path:\n%s", string(goMod))
	}
	if !strings.Contains(string(goMod), "github.com/jackc/pgx/v5") {
		t.Fatalf("generated go.mod should include pgx for database bootstrap:\n%s", string(goMod))
	}

	configGo, err := os.ReadFile(filepath.Join(result.AppDir, "internal/config/config.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(configGo), `loadDotEnv(".env")`) {
		t.Fatalf("generated config should load .env:\n%s", string(configGo))
	}

	readme, err := os.ReadFile(filepath.Join(result.AppDir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "go mod tidy") {
		t.Fatalf("generated README should mention go mod tidy:\n%s", string(readme))
	}
	if !strings.Contains(string(readme), "creates the configured PostgreSQL database") {
		t.Fatalf("generated README should mention database creation:\n%s", string(readme))
	}
}

func TestGenerateAppRejectsExistingDestination(t *testing.T) {
	outputDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(outputDir, "billing"), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := GenerateApp(Options{Name: "billing", OutputDir: outputDir})
	if err == nil {
		t.Fatal("expected existing destination to return an error")
	}
}

func TestGenerateAppRejectsUnsupportedStack(t *testing.T) {
	_, err := GenerateApp(Options{
		Name:      "billing",
		OutputDir: t.TempDir(),
		DB:        "sqlite",
		ORM:       "gorm",
		Web:       "gin",
	})
	if err == nil {
		t.Fatal("expected unsupported database to return an error")
	}
}
