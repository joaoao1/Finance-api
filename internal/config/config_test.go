package config

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// definirAmbiente limpa todas as variáveis lidas por Carregar e aplica os
// valores informados, para os testes não dependerem da máquina onde rodam.
func definirAmbiente(t *testing.T, valores map[string]string) {
	t.Helper()
	for _, chave := range []string{
		"PORT", "POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER",
		"POSTGRES_PASSWORD", "POSTGRES_DB", "POSTGRES_SSLMODE",
		"CADASTRO_ABERTO", "COOKIE_SEGURO",
	} {
		t.Setenv(chave, valores[chave])
	}
}

func TestCarregarUsaPadroesEEscapaSenha(t *testing.T) {
	const senha = "p@ss/w:rd?#%"
	definirAmbiente(t, map[string]string{
		"POSTGRES_USER":     "carteira",
		"POSTGRES_PASSWORD": senha,
		"POSTGRES_DB":       "carteira_db",
	})

	cfg, err := Carregar()
	if err != nil {
		t.Fatalf("Carregar() erro = %v", err)
	}
	if cfg.Porta != "8080" {
		t.Errorf("Porta = %q, esperado 8080", cfg.Porta)
	}

	if !cfg.CadastroAberto || !cfg.CookieSeguro {
		t.Errorf("CadastroAberto = %v e CookieSeguro = %v, esperado true", cfg.CadastroAberto, cfg.CookieSeguro)
	}

	// Interpreta a URL com o driver real para provar que nada se perdeu.
	conexao, err := pgx.ParseConfig(cfg.URLBanco)
	if err != nil {
		t.Fatalf("ParseConfig() erro = %v", err)
	}
	if conexao.Host != "localhost" || conexao.Port != 5432 {
		t.Errorf("endereço = %s:%d, esperado localhost:5432", conexao.Host, conexao.Port)
	}
	if conexao.User != "carteira" || conexao.Password != senha || conexao.Database != "carteira_db" {
		t.Errorf("as credenciais foram alteradas ao montar a URL")
	}
}

func TestCarregarListaVariaveisFaltando(t *testing.T) {
	definirAmbiente(t, map[string]string{"POSTGRES_USER": "carteira"})

	_, err := Carregar()
	if err == nil {
		t.Fatal("Carregar() deveria retornar erro")
	}
	for _, chave := range []string{"POSTGRES_PASSWORD", "POSTGRES_DB"} {
		if !strings.Contains(err.Error(), chave) {
			t.Errorf("o erro %q não menciona %s", err, chave)
		}
	}
}

func TestCarregarBooleanos(t *testing.T) {
	valores := map[string]string{
		"POSTGRES_USER": "carteira", "POSTGRES_PASSWORD": "senha", "POSTGRES_DB": "carteira",
		"CADASTRO_ABERTO": "false", "COOKIE_SEGURO": "false",
	}
	definirAmbiente(t, valores)
	cfg, err := Carregar()
	if err != nil {
		t.Fatalf("Carregar() erro = %v", err)
	}
	if cfg.CadastroAberto || cfg.CookieSeguro {
		t.Errorf("CadastroAberto = %v e CookieSeguro = %v, esperado false", cfg.CadastroAberto, cfg.CookieSeguro)
	}

	// Um erro de digitação não pode deixar o cadastro aberto sem aviso.
	valores["CADASTRO_ABERTO"] = "nao"
	definirAmbiente(t, valores)
	if _, err := Carregar(); err == nil || !strings.Contains(err.Error(), "CADASTRO_ABERTO") {
		t.Errorf("erro = %v, esperado um que mencione CADASTRO_ABERTO", err)
	}
}
