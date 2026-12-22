// Package config carrega as configurações da aplicação a partir das variáveis
// de ambiente.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config reúne tudo o que a aplicação precisa para iniciar.
type Config struct {
	Porta    string
	URLBanco string
}

// CarregarArquivoEnv copia as variáveis do arquivo .env, se ele existir, para o
// ambiente. É uma conveniência local; as variáveis já definidas têm prioridade.
func CarregarArquivoEnv() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("carregar .env: %w", err)
	}
	return nil
}

// Carregar lê as configurações do ambiente. O erro retornado lista todas as
// variáveis obrigatórias que estiverem faltando.
func Carregar() (Config, error) {
	var faltando []string
	obrigatoria := func(chave string) string {
		valor := os.Getenv(chave)
		if valor == "" {
			faltando = append(faltando, chave)
		}
		return valor
	}

	usuario := obrigatoria("POSTGRES_USER")
	senha := obrigatoria("POSTGRES_PASSWORD")
	nome := obrigatoria("POSTGRES_DB")
	if len(faltando) > 0 {
		return Config{}, fmt.Errorf("variáveis de ambiente faltando: %s", strings.Join(faltando, ", "))
	}

	// url.URL escapa os caracteres especiais que a senha possa ter.
	urlBanco := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(usuario, senha),
		Host:     net.JoinHostPort(valorOuPadrao("POSTGRES_HOST", "localhost"), valorOuPadrao("POSTGRES_PORT", "5432")),
		Path:     nome,
		RawQuery: url.Values{"sslmode": {valorOuPadrao("POSTGRES_SSLMODE", "disable")}}.Encode(),
	}

	return Config{
		Porta:    valorOuPadrao("PORT", "8080"),
		URLBanco: urlBanco.String(),
	}, nil
}

func valorOuPadrao(chave, padrao string) string {
	if valor := os.Getenv(chave); valor != "" {
		return valor
	}
	return padrao
}
