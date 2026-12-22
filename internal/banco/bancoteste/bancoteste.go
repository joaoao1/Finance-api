// Package bancoteste cria bancos temporários para os testes de integração.
package bancoteste

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joaoao1/carteira-virtual/internal/banco"
)

// Vazio cria um banco exclusivo para o teste e o apaga no final.
func Vazio(t *testing.T) string {
	t.Helper()
	urlServidor := os.Getenv("TESTE_URL_BANCO")
	if urlServidor == "" {
		t.Skip("TESTE_URL_BANCO não definida; veja o README")
	}
	ctx := context.Background()
	conexao, err := pgx.Connect(ctx, urlServidor)
	if err != nil {
		t.Fatalf("conectar ao servidor de teste: %v", err)
	}
	t.Cleanup(func() { conexao.Close(ctx) })

	nome := "teste_" + strings.ToLower(rand.Text())
	if _, err := conexao.Exec(ctx, "CREATE DATABASE "+nome); err != nil {
		t.Fatalf("criar banco de teste: %v", err)
	}
	t.Cleanup(func() {
		if _, err := conexao.Exec(ctx, "DROP DATABASE "+nome+" WITH (FORCE)"); err != nil {
			t.Errorf("apagar banco de teste: %v", err)
		}
	})

	u, err := url.Parse(urlServidor)
	if err != nil {
		t.Fatalf("interpretar TESTE_URL_BANCO: %v", err)
	}
	u.Path = "/" + nome
	return u.String()
}

// Migrado cria um banco temporário com todas as tabelas e abre um pool nele.
func Migrado(t *testing.T) *pgxpool.Pool {
	t.Helper()
	urlBanco := Vazio(t)
	migrador, err := banco.NovoMigrador(urlBanco)
	if err != nil {
		t.Fatalf("NovoMigrador() erro = %v", err)
	}
	defer migrador.Close()
	if _, err := migrador.Up(context.Background()); err != nil {
		t.Fatalf("aplicar migrations: %v", err)
	}
	pool, err := banco.Conectar(context.Background(), urlBanco)
	if err != nil {
		t.Fatalf("Conectar() erro = %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}
