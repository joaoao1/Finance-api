// Package autenticacao cuida do cadastro de usuários e das sessões de login.
package autenticacao

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/joaoao1/carteira-virtual/internal/banco/repositorio"
)

// DuracaoSessao é por quanto tempo um login permanece válido.
const DuracaoSessao = 7 * 24 * time.Hour

const (
	tamanhoMinimoSenha = 10
	tamanhoMaximoSenha = 128
	tamanhoMaximoNome  = 100
	tamanhoMaximoEmail = 254

	// Cada hash usa 19 MiB; o limite evita que muitos logins simultâneos
	// esgotem a memória.
	maximoHashesSimultaneos = 4

	codigoViolacaoUnicidade = "23505"
)

var (
	ErrCadastroFechado      = errors.New("o cadastro de novos usuários está fechado")
	ErrEmailEmUso           = errors.New("este e-mail já está cadastrado")
	ErrCredenciaisInvalidas = errors.New("e-mail ou senha incorretos")
	ErrSessaoInvalida       = errors.New("sessão inválida ou expirada")
)

// ErroValidacao descreve um dado que o usuário precisa corrigir.
type ErroValidacao struct{ Mensagem string }

func (e ErroValidacao) Error() string { return e.Mensagem }

// Servico implementa as regras de cadastro e login.
type Servico struct {
	repo           *repositorio.Queries
	cadastroAberto bool
	vagasHash      chan struct{}
	hashFicticio   string
}

// NovoServico cria o serviço. Com cadastroAberto falso, só quem já tem usuário
// consegue entrar.
func NovoServico(repo *repositorio.Queries, cadastroAberto bool) *Servico {
	return &Servico{
		repo:           repo,
		cadastroAberto: cadastroAberto,
		vagasHash:      make(chan struct{}, maximoHashesSimultaneos),
		hashFicticio:   gerarHash(rand.Text()),
	}
}

// Cadastrar cria um usuário. Não inicia uma sessão.
func (s *Servico) Cadastrar(ctx context.Context, nome, email, senha string) (repositorio.Usuario, error) {
	if !s.cadastroAberto {
		return repositorio.Usuario{}, ErrCadastroFechado
	}
	nome, email = strings.TrimSpace(nome), strings.TrimSpace(email)
	if err := validarCadastro(nome, email, senha); err != nil {
		return repositorio.Usuario{}, err
	}

	liberar, err := s.reservarHash(ctx)
	if err != nil {
		return repositorio.Usuario{}, err
	}
	hash := gerarHash(senha)
	liberar()

	usuario, err := s.repo.CriarUsuario(ctx, repositorio.CriarUsuarioParams{Nome: nome, Email: email, SenhaHash: hash})
	var erroPg *pgconn.PgError
	if errors.As(err, &erroPg) && erroPg.Code == codigoViolacaoUnicidade {
		return repositorio.Usuario{}, ErrEmailEmUso
	}
	if err != nil {
		return repositorio.Usuario{}, fmt.Errorf("criar usuário: %w", err)
	}
	return usuario, nil
}

// Entrar confere as credenciais e inicia uma sessão, devolvendo o token que
// identifica o usuário nas próximas requisições.
func (s *Servico) Entrar(ctx context.Context, email, senha string) (string, repositorio.Usuario, error) {
	email = strings.TrimSpace(email)
	// Nenhum usuário tem dados assim; recusar aqui evita trabalho inútil.
	if len(senha) > tamanhoMaximoSenha || len(email) > tamanhoMaximoEmail || temCaractereDeControle(email) {
		return "", repositorio.Usuario{}, ErrCredenciaisInvalidas
	}

	usuario, err := s.repo.BuscarUsuarioPorEmail(ctx, email)
	encontrado := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", repositorio.Usuario{}, fmt.Errorf("buscar usuário: %w", err)
	}

	// Sem usuário, compara com um hash fictício: a resposta leva o mesmo tempo
	// e não revela quais e-mails estão cadastrados.
	hash := s.hashFicticio
	if encontrado {
		hash = usuario.SenhaHash
	}
	liberar, err := s.reservarHash(ctx)
	if err != nil {
		return "", repositorio.Usuario{}, err
	}
	confere, err := senhaConfere(senha, hash)
	liberar()
	if err != nil {
		return "", repositorio.Usuario{}, fmt.Errorf("conferir senha: %w", err)
	}
	if !encontrado || !confere {
		return "", repositorio.Usuario{}, ErrCredenciaisInvalidas
	}

	if err := s.repo.ApagarSessoesExpiradas(ctx); err != nil {
		return "", repositorio.Usuario{}, fmt.Errorf("apagar sessões expiradas: %w", err)
	}
	token := rand.Text()
	err = s.repo.CriarSessao(ctx, repositorio.CriarSessaoParams{
		TokenHash: hashDoToken(token),
		UsuarioID: usuario.ID,
		ExpiraEm:  time.Now().Add(DuracaoSessao),
	})
	if err != nil {
		return "", repositorio.Usuario{}, fmt.Errorf("criar sessão: %w", err)
	}
	return token, usuario, nil
}

// UsuarioDaSessao devolve o dono de uma sessão ainda válida.
func (s *Servico) UsuarioDaSessao(ctx context.Context, token string) (repositorio.Usuario, error) {
	usuario, err := s.repo.BuscarUsuarioPorSessao(ctx, hashDoToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return repositorio.Usuario{}, ErrSessaoInvalida
	}
	if err != nil {
		return repositorio.Usuario{}, fmt.Errorf("buscar sessão: %w", err)
	}
	return usuario, nil
}

// Sair encerra a sessão. Encerrar uma sessão que não existe não é um erro.
func (s *Servico) Sair(ctx context.Context, token string) error {
	if err := s.repo.ApagarSessao(ctx, hashDoToken(token)); err != nil {
		return fmt.Errorf("apagar sessão: %w", err)
	}
	return nil
}

func (s *Servico) reservarHash(ctx context.Context) (liberar func(), err error) {
	select {
	case s.vagasHash <- struct{}{}:
		return func() { <-s.vagasHash }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// hashDoToken usa SHA-256, e não Argon2, porque o token já é aleatório e longo
// demais para ser adivinhado.
func hashDoToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

func validarCadastro(nome, email, senha string) error {
	if nome == "" || utf8.RuneCountInString(nome) > tamanhoMaximoNome || temCaractereDeControle(nome) {
		return ErroValidacao{fmt.Sprintf("informe um nome de até %d caracteres", tamanhoMaximoNome)}
	}
	// ParseAddress também aceita "Nome <email>"; a comparação exige só o e-mail.
	endereco, err := mail.ParseAddress(email)
	if err != nil || endereco.Address != email || len(email) > tamanhoMaximoEmail || temCaractereDeControle(email) {
		return ErroValidacao{"informe um e-mail válido"}
	}
	if utf8.RuneCountInString(senha) < tamanhoMinimoSenha {
		return ErroValidacao{fmt.Sprintf("a senha deve ter pelo menos %d caracteres", tamanhoMinimoSenha)}
	}
	if len(senha) > tamanhoMaximoSenha {
		return ErroValidacao{"a senha é longa demais"}
	}
	return nil
}

func temCaractereDeControle(texto string) bool {
	return strings.ContainsFunc(texto, unicode.IsControl)
}
