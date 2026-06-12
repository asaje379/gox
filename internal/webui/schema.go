package webui

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

type FieldType string

const (
	FieldString FieldType = "string"
	FieldBool   FieldType = "bool"
	FieldSelect FieldType = "select"
	FieldList   FieldType = "list"
)

type Field struct {
	Name        string    `json:"name"`
	Flag        string    `json:"flag,omitempty"`
	Label       string    `json:"label"`
	Type        FieldType `json:"type"`
	Required    bool      `json:"required,omitempty"`
	Default     string    `json:"default,omitempty"`
	Choices     []string  `json:"choices,omitempty"`
	Placeholder string    `json:"placeholder,omitempty"`
	Sensitive   bool      `json:"sensitive,omitempty"`
}

type Command struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Path        []string `json:"path"`
	Arguments   []Field  `json:"arguments,omitempty"`
	Options     []Field  `json:"options,omitempty"`
	Sensitive   bool     `json:"sensitive,omitempty"`
}

type CommandRequest struct {
	CommandID string            `json:"command_id"`
	Values    map[string]string `json:"values"`
	Confirmed bool              `json:"confirmed"`
}

type CommandResult struct {
	Args                 []string `json:"args"`
	Command              string   `json:"command"`
	RequiresConfirmation bool     `json:"requires_confirmation"`
}

var ErrCommandNotFound = errors.New("command not found")
var ErrConfirmationRequired = errors.New("confirmation required")

func DefaultSchema() []Command {
	return []Command{
		{
			ID:          "create-app",
			Label:       "Create app",
			Description: "Generate a new GoAdminX application",
			Path:        []string{"create", "app"},
			Sensitive:   true,
			Arguments: []Field{
				{Name: "name", Label: "Name", Type: FieldString, Required: true, Placeholder: "billing"},
			},
			Options: []Field{
				{Name: "module", Flag: "module", Label: "Module", Type: FieldString, Placeholder: "example.com/billing"},
				{Name: "output", Flag: "output", Label: "Output", Type: FieldString, Placeholder: "."},
				{Name: "db", Flag: "db", Label: "Database", Type: FieldSelect, Default: "postgres", Choices: []string{"postgres"}},
				{Name: "orm", Flag: "orm", Label: "ORM", Type: FieldSelect, Default: "gorm", Choices: []string{"gorm"}},
				{Name: "web", Flag: "web", Label: "Web", Type: FieldSelect, Default: "gin", Choices: []string{"gin"}},
			},
		},
		{
			ID:          "create-model",
			Label:       "Create model",
			Description: "Generate a model in an existing app",
			Path:        []string{"create", "model"},
			Sensitive:   true,
			Arguments: []Field{
				{Name: "name", Label: "Name", Type: FieldString, Required: true, Placeholder: "Taxpayer"},
				{Name: "fields", Label: "Fields", Type: FieldList, Required: true, Placeholder: "name:string email:string"},
			},
			Options: []Field{
				{Name: "app-dir", Flag: "app-dir", Label: "App dir", Type: FieldString, Default: "."},
			},
		},
		{
			ID:          "create-crud",
			Label:       "Create CRUD",
			Description: "Generate API and admin CRUD files",
			Path:        []string{"create", "crud"},
			Sensitive:   true,
			Arguments: []Field{
				{Name: "name", Label: "Name", Type: FieldString, Required: true, Placeholder: "Taxpayer"},
				{Name: "fields", Label: "Fields", Type: FieldList, Placeholder: "name:string email:string"},
			},
			Options: []Field{
				{Name: "app-dir", Flag: "app-dir", Label: "App dir", Type: FieldString, Default: "."},
				{Name: "admin", Flag: "admin", Label: "Admin", Type: FieldBool},
				{Name: "api", Flag: "api", Label: "API", Type: FieldBool, Default: "true"},
				{Name: "soft-delete", Flag: "soft-delete", Label: "Soft delete", Type: FieldBool},
			},
		},
		{
			ID:          "create-task",
			Label:       "Create task",
			Description: "Generate an async worker task",
			Path:        []string{"create", "task"},
			Sensitive:   true,
			Arguments: []Field{
				{Name: "name", Label: "Name", Type: FieldString, Required: true, Placeholder: "SendWelcomeEmail"},
			},
			Options: []Field{
				{Name: "app-dir", Flag: "app-dir", Label: "App dir", Type: FieldString, Default: "."},
			},
		},
		{
			ID:          "create-importer",
			Label:       "Create importer",
			Description: "Generate an importer extension",
			Path:        []string{"create", "importer"},
			Sensitive:   true,
			Arguments: []Field{
				{Name: "name", Label: "Resource", Type: FieldString, Required: true, Placeholder: "Products"},
			},
			Options: []Field{
				{Name: "app-dir", Flag: "app-dir", Label: "App dir", Type: FieldString, Default: "."},
				{Name: "source", Flag: "source", Label: "Source", Type: FieldSelect, Default: "csv", Choices: []string{"csv", "excel"}},
			},
		},
		{
			ID:          "create-exporter",
			Label:       "Create exporter",
			Description: "Generate an exporter extension",
			Path:        []string{"create", "exporter"},
			Sensitive:   true,
			Arguments: []Field{
				{Name: "name", Label: "Resource", Type: FieldString, Required: true, Placeholder: "Products"},
			},
			Options: []Field{
				{Name: "app-dir", Flag: "app-dir", Label: "App dir", Type: FieldString, Default: "."},
				{Name: "format", Flag: "format", Label: "Format", Type: FieldSelect, Default: "csv", Choices: []string{"csv", "excel", "pdf"}},
			},
		},
		{
			ID:          "create-admin-user",
			Label:       "Create admin user",
			Description: "Create a superuser in the generated app database",
			Path:        []string{"create", "admin-user"},
			Sensitive:   true,
			Options: []Field{
				{Name: "database-url", Flag: "database-url", Label: "Database URL", Type: FieldString},
				{Name: "email", Flag: "email", Label: "Email", Type: FieldString},
				{Name: "password", Flag: "password", Label: "Password", Type: FieldString},
				{Name: "name", Flag: "name", Label: "Name", Type: FieldString},
			},
		},
		{
			ID:          "health",
			Label:       "Health",
			Description: "Check a generated application",
			Path:        []string{"health"},
			Options: []Field{
				{Name: "addr", Flag: "addr", Label: "Address", Type: FieldString, Default: "http://localhost:8080"},
				{Name: "wait", Flag: "wait", Label: "Wait", Type: FieldBool},
				{Name: "timeout", Flag: "timeout", Label: "Timeout", Type: FieldString, Default: "30s"},
				{Name: "json", Flag: "json", Label: "JSON", Type: FieldBool},
			},
		},
		{
			ID:          "doctor",
			Label:       "Doctor",
			Description: "Diagnose a generated application",
			Path:        []string{"doctor"},
			Options: []Field{
				{Name: "app-dir", Flag: "app-dir", Label: "App dir", Type: FieldString, Default: "."},
				{Name: "scope", Flag: "scope", Label: "Scope", Type: FieldSelect, Choices: []string{"", "auth", "crud", "admin", "queue", "storage", "security"}},
				{Name: "from-errors", Flag: "from-errors", Label: "Errors file", Type: FieldString, Placeholder: "storage/logs/errors.log"},
				{Name: "json", Flag: "json", Label: "JSON", Type: FieldBool},
				{Name: "fix", Flag: "fix", Label: "Fix", Type: FieldBool, Sensitive: true},
			},
		},
		{
			ID:          "serve",
			Label:       "Serve",
			Description: "Start the generated application server",
			Path:        []string{"serve"},
			Sensitive:   true,
			Options: []Field{
				{Name: "app-dir", Flag: "app-dir", Label: "App dir", Type: FieldString, Default: "."},
			},
		},
		{
			ID:          "migrate",
			Label:       "Migrate",
			Description: "Run database migrations",
			Path:        []string{"migrate"},
			Sensitive:   true,
			Options: []Field{
				{Name: "app-dir", Flag: "app-dir", Label: "App dir", Type: FieldString, Default: "."},
				{Name: "database-url", Flag: "database-url", Label: "Database URL", Type: FieldString},
			},
		},
	}
}

func BuildCommand(schema []Command, request CommandRequest) (CommandResult, error) {
	command, ok := findCommand(schema, request.CommandID)
	if !ok {
		return CommandResult{}, fmt.Errorf("%w: %s", ErrCommandNotFound, request.CommandID)
	}
	values := request.Values
	if values == nil {
		values = map[string]string{}
	}

	args := append([]string(nil), command.Path...)
	requiresConfirmation := command.Sensitive
	for _, field := range command.Arguments {
		value := strings.TrimSpace(values[field.Name])
		if field.Required && value == "" {
			return CommandResult{}, fmt.Errorf("%s is required", field.Name)
		}
		args = appendFieldValue(args, field, value)
	}
	for _, field := range command.Options {
		value := strings.TrimSpace(values[field.Name])
		if value == "" {
			value = field.Default
		}
		if field.Sensitive && truthy(value) {
			requiresConfirmation = true
		}
		args = appendOption(args, field, value)
	}

	return CommandResult{
		Args:                 args,
		Command:              "gox " + shellJoin(args),
		RequiresConfirmation: requiresConfirmation,
	}, nil
}

func BuildConfirmedCommand(schema []Command, request CommandRequest) (CommandResult, error) {
	result, err := BuildCommand(schema, request)
	if err != nil {
		return CommandResult{}, err
	}
	if result.RequiresConfirmation && !request.Confirmed {
		return result, ErrConfirmationRequired
	}
	return result, nil
}

func findCommand(schema []Command, id string) (Command, bool) {
	for _, command := range schema {
		if command.ID == id {
			return command, true
		}
	}
	return Command{}, false
}

func appendFieldValue(args []string, field Field, value string) []string {
	if value == "" {
		return args
	}
	if field.Type == FieldList {
		return append(args, strings.Fields(value)...)
	}
	return append(args, value)
}

func appendOption(args []string, field Field, value string) []string {
	if field.Flag == "" || value == "" {
		return args
	}
	if field.Type == FieldBool {
		if truthy(value) && field.Default != "true" {
			return append(args, "--"+field.Flag)
		}
		if !truthy(value) && field.Default == "true" {
			return append(args, "--"+field.Flag+"=false")
		}
		return args
	}
	if value == field.Default {
		return args
	}
	return append(args, "--"+field.Flag, value)
}

func truthy(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}

func shellJoin(args []string) string {
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, shellQuote(arg))
	}
	return strings.Join(quoted, " ")
}

func shellQuote(arg string) string {
	if arg == "" {
		return "''"
	}
	if strings.ContainsAny(arg, " \t\n'\"$\\") {
		return "'" + strings.ReplaceAll(arg, "'", "'\\''") + "'"
	}
	return arg
}

func CommandIDs(schema []Command) []string {
	ids := make([]string, 0, len(schema))
	for _, command := range schema {
		ids = append(ids, command.ID)
	}
	sort.Strings(ids)
	return ids
}
