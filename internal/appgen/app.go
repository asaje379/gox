package appgen

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/asaje379/gox/internal/generator"
	"github.com/asaje379/gox/templates"
)

type Options struct {
	Name       string
	ModulePath string
	OutputDir  string
	DB         string
	ORM        string
	Web        string
}

type Result struct {
	AppDir string
}

var appNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)

func GenerateApp(options Options) (Result, error) {
	if options.Name == "" {
		return Result{}, errors.New("app name is required")
	}
	if !appNamePattern.MatchString(options.Name) {
		return Result{}, fmt.Errorf("invalid app name %q: use letters, numbers, dash or underscore, starting with a letter", options.Name)
	}

	if options.OutputDir == "" {
		options.OutputDir = "."
	}
	if options.ModulePath == "" {
		options.ModulePath = options.Name
	}
	if options.DB == "" {
		options.DB = "postgres"
	}
	if options.ORM == "" {
		options.ORM = "gorm"
	}
	if options.Web == "" {
		options.Web = "gin"
	}
	if options.DB != "postgres" {
		return Result{}, fmt.Errorf("unsupported db %q: only postgres is supported in phase 1", options.DB)
	}
	if options.ORM != "gorm" {
		return Result{}, fmt.Errorf("unsupported orm %q: only gorm is supported in phase 1", options.ORM)
	}
	if options.Web != "gin" {
		return Result{}, fmt.Errorf("unsupported web adapter %q: only gin is supported in phase 1", options.Web)
	}

	appDir := filepath.Join(options.OutputDir, options.Name)
	if _, err := os.Stat(appDir); err == nil {
		return Result{}, fmt.Errorf("destination %q already exists", appDir)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Result{}, err
	}

	data := generator.TemplateData{
		"AppName":    options.Name,
		"ModulePath": options.ModulePath,
		"DB":         options.DB,
		"ORM":        options.ORM,
		"Web":        options.Web,
	}

	renderer := generator.NewRenderer(templates.FS)
	if err := renderer.RenderDir("app", appDir, data); err != nil {
		return Result{}, err
	}

	return Result{AppDir: appDir}, nil
}
