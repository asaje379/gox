package crudgen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ModifyOptions struct {
	AppDir     string
	ModulePath string
	Name       string
	FieldArgs  []string
}

func ModifyModel(options ModifyOptions) error {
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

	existing, err := LoadSpec(options.AppDir, options.Name)
	if err != nil {
		return fmt.Errorf("model %q not found: %w", options.Name, err)
	}

	newFields, err := parseFieldArgs(options.FieldArgs)
	if err != nil {
		return err
	}

	merged := mergeFields(existing.Fields, newFields)
	if len(merged) == len(existing.Fields) {
		return fmt.Errorf("no new fields to add to %s", options.Name)
	}
	existing.Fields = merged

	if err := existing.Save(options.AppDir); err != nil {
		return err
	}

	genOptions := Options{AppDir: options.AppDir, ModulePath: options.ModulePath, Spec: existing}
	moduleDir := filepath.Join(options.AppDir, "internal", "modules", existing.Package)
	modelPath := filepath.Join(moduleDir, "model.go")
	if err := renderFile(modelPath, modelTemplate, genOptions); err != nil {
		return err
	}
	return gofmtFiles(modelPath)
}

func ModifyCRUD(options ModifyOptions) error {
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

	existing, err := LoadSpec(options.AppDir, options.Name)
	if err != nil {
		return fmt.Errorf("model %q not found: %w", options.Name, err)
	}

	if len(options.FieldArgs) > 0 {
		newFields, err := parseFieldArgs(options.FieldArgs)
		if err != nil {
			return err
		}
		merged := mergeFields(existing.Fields, newFields)
		existing.Fields = merged
	}

	if err := existing.Save(options.AppDir); err != nil {
		return err
	}

	return GenerateCRUD(Options{AppDir: options.AppDir, ModulePath: options.ModulePath, Spec: existing})
}

func DeleteModel(appDir, name string) error {
	if appDir == "" {
		appDir = "."
	}

	spec, err := LoadSpec(appDir, name)
	if err != nil {
		return fmt.Errorf("model %q not found: %w", name, err)
	}

	modelPath := filepath.Join(appDir, "internal", "modules", spec.Package, "model.go")
	if err := os.Remove(modelPath); err != nil && !os.IsNotExist(err) {
		return err
	}

	if err := os.Remove(spec.MetadataPath(appDir)); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

func DeleteCRUD(appDir, name string) error {
	if appDir == "" {
		appDir = "."
	}

	spec, err := LoadSpec(appDir, name)
	if err != nil {
		return fmt.Errorf("model %q not found: %w", name, err)
	}

	moduleDir := filepath.Join(appDir, "internal", "modules", spec.Package)
	_ = os.RemoveAll(moduleDir)

	_ = os.Remove(spec.MetadataPath(appDir))

	removeCRUDInsertion(
		filepath.Join(appDir, "internal", "app", "router.go"),
		fmt.Sprintf("\t\"%s/internal/modules/%s\"", readModulePathOr(appDir), spec.Package),
		"// goadminx:module-imports",
	)
	removeCRUDInsertion(
		filepath.Join(appDir, "internal", "app", "router.go"),
		fmt.Sprintf("%s.NewService(%s.NewRepository(db))", spec.Package, spec.Package),
		"// goadminx:register-routes",
	)
	routeImport := fmt.Sprintf("\t\"%s/internal/modules/%s\"\n", readModulePathOr(appDir), spec.Package)
	removeLine(filepath.Join(appDir, "internal", "app", "router.go"), routeImport)

	adminRegister := fmt.Sprintf("\tadminRegistry.Register(%s.AdminResource())\n", spec.Package)
	removeLine(filepath.Join(appDir, "internal", "app", "router.go"), adminRegister)

	adminRoute := fmt.Sprintf("\t%s.RegisterAdminRoutes(adminGroup,", spec.Package)
	removeLineContaining(filepath.Join(appDir, "internal", "app", "router.go"), adminRoute)

	routeReg := fmt.Sprintf("\t%s.RegisterRoutes(authenticated,", spec.Package)
	removeLineContaining(filepath.Join(appDir, "internal", "app", "router.go"), routeReg)

	migrateImport := fmt.Sprintf("\t\"%s/internal/modules/%s\"\n", readModulePathOr(appDir), spec.Package)
	removeLine(filepath.Join(appDir, "internal", "database", "migrate.go"), migrateImport)

	migrateCall := fmt.Sprintf("\tif err := %s.AutoMigrate(db);", spec.Package)
	removeLineContaining(filepath.Join(appDir, "internal", "database", "migrate.go"), migrateCall)

	return gofmtFiles(
		filepath.Join(appDir, "internal", "app", "router.go"),
		filepath.Join(appDir, "internal", "database", "migrate.go"),
	)
}

func removeCRUDInsertion(path, needle, marker string) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return
	}
	content := string(payload)
	if !strings.Contains(content, needle) {
		return
	}
	content = strings.Replace(content, needle+"\t"+marker, marker, 1)
	content = strings.Replace(content, needle+marker, marker, 1)
	_ = os.WriteFile(path, []byte(content), 0o644)
}

func removeLine(path, line string) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return
	}
	content := string(payload)
	if !strings.Contains(content, line) {
		return
	}
	content = strings.Replace(content, line, "", 1)
	_ = os.WriteFile(path, []byte(content), 0o644)
}

func removeLineContaining(path, needle string) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := strings.Split(string(payload), "\n")
	var filtered []string
	for _, line := range lines {
		if !strings.Contains(line, needle) {
			filtered = append(filtered, line)
		}
	}
	_ = os.WriteFile(path, []byte(strings.Join(filtered, "\n")), 0o644)
}

func parseFieldArgs(args []string) ([]Field, error) {
	fields := make([]Field, 0, len(args))
	for _, arg := range args {
		field, err := parseField(arg)
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
	}
	return fields, nil
}

func mergeFields(existing, newFields []Field) []Field {
	seen := map[string]bool{}
	for _, f := range existing {
		seen[f.JSON] = true
	}
	for _, f := range newFields {
		if !seen[f.JSON] {
			existing = append(existing, f)
			seen[f.JSON] = true
		}
	}
	return existing
}

func readModulePathOr(appDir string) string {
	modulePath, _ := readModulePath(appDir)
	return modulePath
}
