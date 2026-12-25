// Package passport exposes embedded database migrations and frontend static asset filesystems.
package passport

import "embed"

// MigrationsFS embeds all goose SQL migration scripts under db/migrations for automatic single-binary schema setup.
//
//go:embed db/migrations/*.sql
var MigrationsFS embed.FS
