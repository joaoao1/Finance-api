// Package banco gerencia o pool de conexões com o PostgreSQL.
package banco

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const tempoLimiteConexao = 5 * time.Second

// Conectar abre o pool de conexões e confirma que o banco responde. Assim, uma
// configuração errada aparece na inicialização, e não na primeira requisição.
func Conectar(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("criar pool de conexões: %w", err)
	}

	ctx, cancelar := context.WithTimeout(ctx, tempoLimiteConexao)
	defer cancelar()
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("testar conexão: %w", err)
	}
	return pool, nil
}
