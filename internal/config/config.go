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
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config reúne tudo o que a aplicação precisa para iniciar.
type Config struct {
	Porta    string
	URLBanco string

	// CadastroAberto permite que qualquer pessoa crie um usuário.
	CadastroAberto bool
	// CookieSeguro envia o cookie de sessão somente por HTTPS.
	CookieSeguro bool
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

	cadastroAberto, err := booleano("CADASTRO_ABERTO", true)
	if err != nil {
		return Config{}, err
	}
	cookieSeguro, err := booleano("COOKIE_SEGURO", true)
	if err != nil {
		return Config{}, err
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
		Porta:          valorOuPadrao("PORT", "8080"),
		URLBanco:       urlBanco.String(),
		CadastroAberto: cadastroAberto,
		CookieSeguro:   cookieSeguro,
	}, nil
}

func valorOuPadrao(chave, padrao string) string {
	if valor := os.Getenv(chave); valor != "" {
		return valor
	}
	return padrao
}

func booleano(chave string, padrao bool) (bool, error) {
	texto := os.Getenv(chave)
	if texto == "" {
		return padrao, nil
	}
	valor, err := strconv.ParseBool(texto)
	if err != nil {
		return false, fmt.Errorf("%s deve ser true ou false, e não %q", chave, texto)
	}
	return valor, nil
}
