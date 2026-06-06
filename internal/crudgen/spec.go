package crudgen

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type Field struct {
	Name   string `json:"name"`
	GoName string `json:"go_name"`
	GoType string `json:"go_type"`
	JSON   string `json:"json"`
}

type Spec struct {
	Name       string  `json:"name"`
	Package    string  `json:"package"`
	Route      string  `json:"route"`
	Fields     []Field `json:"fields"`
	SoftDelete bool    `json:"soft_delete"`
}

func NewSpec(name string, fieldArgs []string) (Spec, error) {
	if name == "" {
		return Spec{}, fmt.Errorf("resource name is required")
	}

	spec := Spec{
		Name:    exportName(name),
		Package: packageName(name),
		Route:   packageName(name),
		Fields:  make([]Field, 0, len(fieldArgs)),
	}

	for _, arg := range fieldArgs {
		field, err := parseField(arg)
		if err != nil {
			return Spec{}, err
		}
		spec.Fields = append(spec.Fields, field)
	}

	return spec, nil
}

func (s Spec) MetadataPath(appDir string) string {
	return filepath.Join(appDir, ".gox", "models", strings.ToLower(s.Name)+".json")
}

func (s Spec) Save(appDir string) error {
	path := s.MetadataPath(appDir)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	payload, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, payload, 0o644)
}

func LoadSpec(appDir, name string) (Spec, error) {
	path := filepath.Join(appDir, ".gox", "models", strings.ToLower(exportName(name))+".json")
	payload, err := os.ReadFile(path)
	if err != nil {
		return Spec{}, err
	}
	var spec Spec
	if err := json.Unmarshal(payload, &spec); err != nil {
		return Spec{}, err
	}
	return spec, nil
}

func parseField(arg string) (Field, error) {
	parts := strings.Split(arg, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return Field{}, fmt.Errorf("invalid field %q: expected name:type", arg)
	}

	goType, err := mapFieldType(parts[1])
	if err != nil {
		return Field{}, err
	}

	return Field{
		Name:   parts[0],
		GoName: exportName(parts[0]),
		GoType: goType,
		JSON:   snakeName(parts[0]),
	}, nil
}

func mapFieldType(kind string) (string, error) {
	switch strings.ToLower(kind) {
	case "string", "text":
		return "string", nil
	case "int", "integer":
		return "int", nil
	case "float", "float64", "decimal":
		return "float64", nil
	case "bool", "boolean":
		return "bool", nil
	case "time", "datetime":
		return "time.Time", nil
	default:
		return "", fmt.Errorf("unsupported field type %q", kind)
	}
}

func exportName(value string) string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})
	for i, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(strings.ToLower(part))
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, "")
}

func packageName(value string) string {
	name := snakeName(value)
	if strings.HasSuffix(name, "s") {
		return name
	}
	return name + "s"
}

func snakeName(value string) string {
	value = strings.ReplaceAll(value, "-", "_")
	var out []rune
	for i, r := range value {
		if unicode.IsUpper(r) && i > 0 {
			out = append(out, '_')
		}
		out = append(out, unicode.ToLower(r))
	}
	return strings.Trim(strings.Join(strings.FieldsFunc(string(out), func(r rune) bool {
		return r == ' ' || r == '_'
	}), "_"), "_")
}
