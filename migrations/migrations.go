// Package migrations embute no binário os arquivos SQL que criam o esquema.
package migrations

import "embed"

// Arquivos contém as migrations em ordem de execução.
//
//go:embed *.sql
var Arquivos embed.FS
