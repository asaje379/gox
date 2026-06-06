# GoAdminX Framework Notes

This document explains the internal framework conventions for contributors and AI agents.

## Current Architecture

- `cmd/gox`: CLI entrypoint.
- `internal/cli`: Cobra command tree.
- `internal/generator`: template rendering engine.
- `templates/app`: source templates for generated applications.

## Implementation Rule

Each roadmap phase must end with tests, a successful validation run and a commit. Update `ROADMAP.md` before closing the phase so the project can be resumed cleanly.
