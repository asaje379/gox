package templates

import "embed"

// FS contains the project templates used by the GoAdminX generator.
//
//go:embed app/**
var FS embed.FS
