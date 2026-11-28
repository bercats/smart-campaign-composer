// Package migrations embeds the goose SQL files so the setup binary carries them.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
