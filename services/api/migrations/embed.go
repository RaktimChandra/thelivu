// Package migrations embeds the SQL migrations so the API binary can apply them
// itself (`api migrate`), with no separate tool in the container.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
