package banco

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // registra o driver "pgx"
	"github.com/pressly/goose/v3"

	"github.com/joaoao1/carteira-virtual/migrations"
)

// NovoMigrador prepara a execução das migrations. Quem chama deve fechar o
// migrador ao terminar.
func NovoMigrador(url string) (*goose.Provider, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("abrir banco: %w", err)
	}
	migrador, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Arquivos)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("carregar migrations: %w", err)
	}
	return migrador, nil
}
