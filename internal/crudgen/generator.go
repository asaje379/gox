package crudgen

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
)

type Options struct {
	AppDir     string
	ModulePath string
	Spec       Spec
}

func GenerateModel(options Options) error {
	if options.AppDir == "" {
		options.AppDir = "."
	}
	if options.ModulePath == "" {
		modulePath, err := readModulePath(options.AppDir)
		if err != nil {
			return err
		}
		options.ModulePath = modulePath
	}

	if err := options.Spec.Save(options.AppDir); err != nil {
		return err
	}

	moduleDir := filepath.Join(options.AppDir, "internal", "modules", options.Spec.Package)
	modelPath := filepath.Join(moduleDir, "model.go")
	if err := renderFile(modelPath, modelTemplate, options); err != nil {
		return err
	}
	return gofmtFiles(modelPath)
}

func GenerateCRUD(options Options) error {
	if options.AppDir == "" {
		options.AppDir = "."
	}
	if options.ModulePath == "" {
		modulePath, err := readModulePath(options.AppDir)
		if err != nil {
			return err
		}
		options.ModulePath = modulePath
	}
	if len(options.Spec.Fields) == 0 {
		spec, err := LoadSpec(options.AppDir, options.Spec.Name)
		if err != nil {
			return fmt.Errorf("load model metadata: %w", err)
		}
		spec.SoftDelete = options.Spec.SoftDelete
		options.Spec = spec
	}

	moduleDir := filepath.Join(options.AppDir, "internal", "modules", options.Spec.Package)
	files := map[string]string{
		"model.go":            modelTemplate,
		"dto.go":              dtoTemplate,
		"repository.go":       repositoryTemplate,
		"service.go":          serviceTemplate,
		"handler.go":          handlerTemplate,
		"routes.go":           routesTemplate,
		"permissions.go":      permissionsTemplate,
		"admin.go":            adminTemplate,
		"handler_test.go":     handlerTestTemplate,
		"permissions_test.go": permissionsTestTemplate,
	}
	for name, tmpl := range files {
		if err := renderFile(filepath.Join(moduleDir, name), tmpl, options); err != nil {
			return err
		}
	}

	if err := insertOnce(
		filepath.Join(options.AppDir, "internal", "app", "router.go"),
		"// goadminx:module-imports",
		fmt.Sprintf("\t\"%s/internal/modules/%s\"\n", options.ModulePath, options.Spec.Package),
	); err != nil {
		return err
	}
	if err := insertOnce(
		filepath.Join(options.AppDir, "internal", "app", "router.go"),
		"// goadminx:register-routes",
		fmt.Sprintf("\t%s.RegisterRoutes(authenticated, rbacService, %s.NewHandler(%s.NewService(%s.NewRepository(db))))\n", options.Spec.Package, options.Spec.Package, options.Spec.Package, options.Spec.Package),
	); err != nil {
		return err
	}
	if err := insertOnce(
		filepath.Join(options.AppDir, "internal", "app", "router.go"),
		"// goadminx:admin-resources",
		fmt.Sprintf("\tadminRegistry.Register(%s.AdminResource())\n", options.Spec.Package),
	); err != nil {
		return err
	}
	if err := insertOnce(
		filepath.Join(options.AppDir, "internal", "app", "router.go"),
		"// goadminx:admin-routes",
		fmt.Sprintf("\t%s.RegisterAdminRoutes(adminGroup, %s.NewHandler(%s.NewService(%s.NewRepository(db))))\n", options.Spec.Package, options.Spec.Package, options.Spec.Package, options.Spec.Package),
	); err != nil {
		return err
	}
	if err := insertOnce(
		filepath.Join(options.AppDir, "internal", "database", "migrate.go"),
		"// goadminx:migration-imports",
		fmt.Sprintf("\t\"%s/internal/modules/%s\"\n", options.ModulePath, options.Spec.Package),
	); err != nil {
		return err
	}
	if err := insertOnce(
		filepath.Join(options.AppDir, "internal", "database", "migrate.go"),
		"// goadminx:migrations",
		fmt.Sprintf("\tif err := %s.AutoMigrate(db); err != nil {\n\t\treturn err\n\t}\n", options.Spec.Package),
	); err != nil {
		return err
	}
	if err := insertOnceIfMissing(
		filepath.Join(options.AppDir, "internal", "docs", "docs.go"),
		"// goadminx:openapi-paths",
		openAPIPathsInsertion(options.Spec),
		fmt.Sprintf("\"/api/%s\"", options.Spec.Route),
	); err != nil {
		return err
	}

	return gofmtFiles(
		filepath.Join(moduleDir, "model.go"),
		filepath.Join(moduleDir, "dto.go"),
		filepath.Join(moduleDir, "repository.go"),
		filepath.Join(moduleDir, "service.go"),
		filepath.Join(moduleDir, "handler.go"),
		filepath.Join(moduleDir, "routes.go"),
		filepath.Join(moduleDir, "permissions.go"),
		filepath.Join(moduleDir, "admin.go"),
		filepath.Join(moduleDir, "handler_test.go"),
		filepath.Join(moduleDir, "permissions_test.go"),
		filepath.Join(options.AppDir, "internal", "app", "router.go"),
		filepath.Join(options.AppDir, "internal", "database", "migrate.go"),
		filepath.Join(options.AppDir, "internal", "docs", "docs.go"),
	)
}

func openAPIPathsInsertion(spec Spec) string {
	return fmt.Sprintf(
		"\t\t\t\t\"/api/%s\": crudCollectionPath(%q),\n\t\t\t\t\"/api/%s/{id}\": crudItemPath(%q),\n\t\t\t\t\"/api/%s/{id}/restore\": crudRestorePath(%q),\n\t\t\t\t\"/api/%s/{id}/force\": crudForceDeletePath(%q),\n",
		spec.Route,
		spec.Name,
		spec.Route,
		spec.Name,
		spec.Route,
		spec.Name,
		spec.Route,
		spec.Name,
	)
}

func readModulePath(appDir string) (string, error) {
	payload, err := os.ReadFile(filepath.Join(appDir, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(payload), "\n") {
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}
	return "", fmt.Errorf("module path not found in go.mod")
}

func renderFile(path, tmpl string, options Options) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	rendered, err := render(tmpl, options)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(rendered), 0o644)
}

func render(tmpl string, options Options) (string, error) {
	parsed, err := template.New("file").Funcs(template.FuncMap{
		"lower": strings.ToLower,
		"hasTime": func(fields []Field) bool {
			for _, field := range fields {
				if field.GoType == "time.Time" {
					return true
				}
			}
			return false
		},
		"stringFields": func(fields []Field) []Field {
			result := []Field{}
			for _, field := range fields {
				if field.GoType == "string" {
					result = append(result, field)
				}
			}
			return result
		},
		"adminInputType": func(field Field) string {
			switch field.GoType {
			case "int", "float64":
				return "number"
			case "bool":
				return "checkbox"
			case "time.Time":
				return "datetime-local"
			default:
				return "text"
			}
		},
	}).Parse(tmpl)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := parsed.Execute(&out, options); err != nil {
		return "", err
	}
	return out.String(), nil
}

func insertOnce(path, marker, insertion string) error {
	return insertOnceIfMissing(path, marker, insertion, insertion)
}

func insertOnceIfMissing(path, marker, insertion, dedupeNeedle string) error {
	payload, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(payload)
	if dedupeNeedle != "" && strings.Contains(content, dedupeNeedle) {
		return nil
	}
	if strings.Contains(content, insertion) {
		return nil
	}
	if !strings.Contains(content, marker) {
		return fmt.Errorf("marker %q not found in %s", marker, path)
	}
	content = strings.Replace(content, marker, insertion+"\t"+marker, 1)
	return os.WriteFile(path, []byte(content), 0o644)
}

func gofmtFiles(paths ...string) error {
	args := append([]string{"-w"}, paths...)
	cmd := exec.Command("gofmt", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("gofmt failed: %w: %s", err, string(output))
	}
	return nil
}
