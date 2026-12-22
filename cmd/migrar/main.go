// Comando migrar aplica, desfaz e lista as migrations do banco de dados.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/pressly/goose/v3"

	"github.com/joaoao1/carteira-virtual/internal/banco"
	"github.com/joaoao1/carteira-virtual/internal/config"
)

const uso = `uso: go run ./cmd/migrar <comando>

  up      aplica todas as migrations pendentes
  down    desfaz a última migration (apaga os dados das tabelas removidas)
  status  mostra a situação de cada migration`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) != 1 {
		return errors.New(uso)
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt)
	defer parar()

	if err := config.CarregarArquivoEnv(); err != nil {
		return err
	}
	cfg, err := config.Carregar()
	if err != nil {
		return fmt.Errorf("carregar configuração: %w", err)
	}
	migrador, err := banco.NovoMigrador(cfg.URLBanco)
	if err != nil {
		return err
	}
	defer migrador.Close()

	switch args[0] {
	case "up":
		return aplicar(ctx, migrador)
	case "down":
		return desfazer(ctx, migrador)
	case "status":
		return mostrarStatus(ctx, migrador)
	default:
		return fmt.Errorf("comando desconhecido %q\n%s", args[0], uso)
	}
}

func aplicar(ctx context.Context, migrador *goose.Provider) error {
	resultados, err := migrador.Up(ctx)
	if err != nil {
		return fmt.Errorf("aplicar migrations: %w", err)
	}
	if len(resultados) == 0 {
		fmt.Println("nenhuma migration pendente")
	}
	for _, r := range resultados {
		fmt.Println("aplicada:", r.Source.Path)
	}
	return nil
}

func desfazer(ctx context.Context, migrador *goose.Provider) error {
	resultado, err := migrador.Down(ctx)
	if errors.Is(err, goose.ErrNoNextVersion) {
		fmt.Println("nenhuma migration para desfazer")
		return nil
	}
	if err != nil {
		return fmt.Errorf("desfazer migration: %w", err)
	}
	fmt.Println("desfeita:", resultado.Source.Path)
	return nil
}

func mostrarStatus(ctx context.Context, migrador *goose.Provider) error {
	situacoes, err := migrador.Status(ctx)
	if err != nil {
		return fmt.Errorf("consultar migrations: %w", err)
	}
	for _, s := range situacoes {
		situacao := "pendente"
		if s.State == goose.StateApplied {
			situacao = "aplicada"
		}
		fmt.Printf("%s  %s\n", situacao, s.Source.Path)
	}
	return nil
}
