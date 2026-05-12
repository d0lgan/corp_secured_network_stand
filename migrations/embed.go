package migrations

import "embed"

// FS содержит SQL-миграции goose. Файлы добавляются на следующих шагах.
//
//go:embed all:*
var FS embed.FS
