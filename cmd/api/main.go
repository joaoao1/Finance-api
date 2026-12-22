package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/joaoao1/finance-api/internal/banco"
	"github.com/joaoao1/finance-api/internal/config"
	"github.com/joaoao1/finance-api/internal/servidor"
)

func main() {
	if err := executar(); err != nil {
		slog.Error("aplicação encerrada", "erro", err)
		os.Exit(1)
	}
}

// executar fica separada da main para que os defers rodem antes de o processo
// terminar.
func executar() error {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	// O .env é uma conveniência local; as variáveis reais têm prioridade.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("carregar .env: %w", err)
	}

	cfg, err := config.Carregar()
	if err != nil {
		return fmt.Errorf("carregar configuração: %w", err)
	}

	pool, err := banco.Conectar(ctx, cfg.URLBanco)
	if err != nil {
		return fmt.Errorf("conectar ao banco: %w", err)
	}
	defer pool.Close()

	roteador, err := servidor.NovoRoteador(pool)
	if err != nil {
		return fmt.Errorf("criar roteador: %w", err)
	}
	return servidor.Executar(ctx, ":"+cfg.Porta, roteador)
}
