package doctor

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const PromptVersion = "doctor/v1"

type Severity string

const (
	SeverityInfo    Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

type Options struct {
	Root       string
	Scope      string
	ErrorsPath string
}

type Context struct {
	Root          string          `json:"root"`
	ModulePath    string          `json:"module_path"`
	FileCount     int             `json:"file_count"`
	PromptVersion string          `json:"prompt_version"`
	ErrorSignals  []ErrorSignal   `json:"error_signals,omitempty"`
	Prompt        VersionedPrompt `json:"prompt"`
}

type VersionedPrompt struct {
	Version string `json:"version"`
	Text    string `json:"text"`
}

type ErrorSignal struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type Issue struct {
	ID             string   `json:"id"`
	Scope          string   `json:"scope"`
	Severity       Severity `json:"severity"`
	Message        string   `json:"message"`
	Path           string   `json:"path,omitempty"`
	Recommendation string   `json:"recommendation"`
	Fix            *Fix     `json:"fix,omitempty"`
}

type Fix struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Reason  string `json:"reason"`
}

type Report struct {
	Context Context  `json:"context"`
	Scopes  []string `json:"scopes"`
	Healthy bool     `json:"healthy"`
	Issues  []Issue  `json:"issues"`
	Fixes   []Fix    `json:"fixes,omitempty"`
}

var ErrUnknownScope = errors.New("unknown doctor scope")

var allScopes = []string{"auth", "crud", "admin", "queue", "storage", "security"}

var requiredFiles = map[string][]string{
	"base": {
		"go.mod",
		".env.example",
		"Makefile",
		"cmd/server/main.go",
		"internal/app/router.go",
		"internal/config/config.go",
		"internal/database/db.go",
	},
	"auth": {
		"internal/modules/auth/models.go",
		"internal/modules/auth/service.go",
		"internal/modules/auth/routes.go",
		"internal/middleware/auth.go",
	},
	"crud": {
		"internal/shared/list_query.go",
		"internal/shared/response.go",
		"internal/docs/docs.go",
	},
	"admin": {
		"internal/admin/admin.go",
	},
	"queue": {
		"cmd/worker/main.go",
		"internal/queue/queue.go",
		"internal/queue/repository.go",
	},
	"storage": {
		"internal/modules/files/models.go",
		"internal/modules/files/service.go",
		"internal/modules/files/storage.go",
	},
	"security": {
		"internal/middleware/cors.go",
		"internal/middleware/rate_limit.go",
		"internal/middleware/recovery.go",
		"internal/middleware/security_headers.go",
	},
}

func Run(ctx context.Context, options Options) (Report, error) {
	root := options.Root
	if root == "" {
		root = "."
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return Report{}, err
	}

	scopes, err := parseScopes(options.Scope)
	if err != nil {
		return Report{}, err
	}

	modulePath, _ := readModulePath(filepath.Join(absoluteRoot, "go.mod"))
	fileCount, err := countFiles(ctx, absoluteRoot)
	if err != nil {
		return Report{}, err
	}

	report := Report{
		Context: Context{
			Root:          absoluteRoot,
			ModulePath:    modulePath,
			FileCount:     fileCount,
			PromptVersion: PromptVersion,
			Prompt:        Prompt(),
		},
		Scopes: scopes,
	}

	for _, issue := range structuralIssues(absoluteRoot, scopes) {
		report.Issues = append(report.Issues, issue)
		if issue.Fix != nil {
			report.Fixes = append(report.Fixes, *issue.Fix)
		}
	}

	if options.ErrorsPath != "" {
		signals, err := ReadErrorSignals(filepath.Join(absoluteRoot, options.ErrorsPath))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return Report{}, err
		}
		report.Context.ErrorSignals = signals
		for _, signal := range signals {
			report.Issues = append(report.Issues, Issue{
				ID:             "runtime.error_signal",
				Scope:          inferScope(signal.Message),
				Severity:       SeverityWarning,
				Message:        fmt.Sprintf("runtime error signal at line %d", signal.Line),
				Recommendation: "Review the failing handler, reproduce the request locally and add a regression test before applying a fix.",
			})
		}
	}

	report.Healthy = len(report.Issues) == 0
	return report, nil
}

func Prompt() VersionedPrompt {
	return VersionedPrompt{
		Version: PromptVersion,
		Text: strings.Join([]string{
			"You are GoAdminX doctor.",
			"Diagnose generated applications against the CLI framework conventions.",
			"Prefer structural evidence, small diffs, tests and explicit confirmation before writes.",
		}, " "),
	}
}

func ReadErrorSignals(path string) ([]ErrorSignal, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var signals []ErrorSignal
	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Text()
		normalized := strings.ToLower(text)
		if strings.Contains(normalized, " 500 ") || strings.Contains(normalized, "status=500") || strings.Contains(normalized, "panic") {
			signals = append(signals, ErrorSignal{Line: line, Message: strings.TrimSpace(text)})
		}
	}
	return signals, scanner.Err()
}

func Diff(fixes []Fix) string {
	var out strings.Builder
	for _, fix := range fixes {
		lines := strings.Split(strings.TrimSuffix(fix.Content, "\n"), "\n")
		fmt.Fprintf(&out, "--- %s\n", fix.Path)
		fmt.Fprintf(&out, "+++ %s\n", fix.Path)
		fmt.Fprintf(&out, "@@ -0,0 +1,%d @@\n", len(lines))
		for _, line := range lines {
			fmt.Fprintf(&out, "+%s\n", line)
		}
	}
	return out.String()
}

func ApplyFixes(root string, fixes []Fix) error {
	if root == "" {
		root = "."
	}
	for _, fix := range fixes {
		path := filepath.Join(root, fix.Path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(fix.Content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func parseScopes(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" || value == "all" {
		return append([]string(nil), allScopes...), nil
	}
	known := map[string]bool{}
	for _, scope := range allScopes {
		known[scope] = true
	}
	parts := strings.Split(value, ",")
	scopes := make([]string, 0, len(parts))
	for _, part := range parts {
		scope := strings.TrimSpace(part)
		if !known[scope] {
			return nil, fmt.Errorf("%w %q", ErrUnknownScope, scope)
		}
		scopes = append(scopes, scope)
	}
	return scopes, nil
}

func structuralIssues(root string, scopes []string) []Issue {
	checkScopes := append([]string{"base"}, scopes...)
	var issues []Issue
	for _, scope := range checkScopes {
		for _, required := range requiredFiles[scope] {
			if _, err := os.Stat(filepath.Join(root, required)); err == nil {
				continue
			}
			issue := Issue{
				ID:             "structure.missing_file",
				Scope:          scope,
				Severity:       SeverityError,
				Message:        "required framework file is missing",
				Path:           required,
				Recommendation: "Regenerate the app or restore the file from the CLI template source of truth.",
			}
			if fix := defaultFix(required); fix != nil {
				issue.Fix = fix
			}
			issues = append(issues, issue)
		}
	}
	return issues
}

func defaultFix(path string) *Fix {
	switch path {
	case ".env.example":
		return &Fix{
			Path:   path,
			Reason: "Restore the generated application's baseline environment file.",
			Content: strings.Join([]string{
				"APP_ENV=local",
				"APP_ADDR=:8080",
				"DATABASE_URL=postgres://gox:gox@localhost:5432/app?sslmode=disable",
				"JWT_SECRET=change-me-in-production",
				"JWT_ACCESS_TTL=15m",
				"JWT_REFRESH_TTL=168h",
				"CORS_ALLOWED_ORIGINS=*",
				"SWAGGER_ENABLED=true",
				"SWAGGER_USERNAME=admin",
				"SWAGGER_PASSWORD=admin",
				"FILE_STORAGE_ROOT=storage/uploads",
				"FILE_MAX_UPLOAD_BYTES=10485760",
				"RETENTION_UPLOADS_DAYS=7",
				"",
			}, "\n"),
		}
	default:
		return nil
	}
}

func readModulePath(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(content), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	return "", nil
}

func countFiles(ctx context.Context, root string) (int, error) {
	count := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if !entry.IsDir() {
			count++
		}
		return nil
	})
	return count, err
}

func inferScope(message string) string {
	normalized := strings.ToLower(message)
	for _, scope := range allScopes {
		if strings.Contains(normalized, scope) {
			return scope
		}
	}
	if strings.Contains(normalized, "/admin") {
		return "admin"
	}
	if strings.Contains(normalized, "/auth") || strings.Contains(normalized, "jwt") {
		return "auth"
	}
	return "runtime"
}

func Scopes() []string {
	scopes := append([]string(nil), allScopes...)
	sort.Strings(scopes)
	return scopes
}
