package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/joaoao1/carteira-virtual/internal/autenticacao"
	"github.com/joaoao1/carteira-virtual/internal/banco"
	"github.com/joaoao1/carteira-virtual/internal/banco/repositorio"
	"github.com/joaoao1/carteira-virtual/internal/config"
	"github.com/joaoao1/carteira-virtual/internal/servidor"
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

	if err := config.CarregarArquivoEnv(); err != nil {
		return err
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

	servico := autenticacao.NovoServico(repositorio.New(pool), cfg.CadastroAberto)
	roteador, err := servidor.NovoRoteador(pool, servico, cfg.CookieSeguro)
	if err != nil {
		return fmt.Errorf("criar roteador: %w", err)
	}
	return servidor.Executar(ctx, ":"+cfg.Porta, roteador)
}
