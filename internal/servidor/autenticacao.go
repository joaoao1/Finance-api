package servidor

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/joaoao1/carteira-virtual/internal/autenticacao"
	"github.com/joaoao1/carteira-virtual/internal/banco/repositorio"
)

const (
	nomeCookieSessao = "sessao"
	chaveUsuario     = "usuario"
)

type rotasAutenticacao struct {
	servico      *autenticacao.Servico
	cookieSeguro bool
}

// respostaUsuario define o que a API mostra de um usuário. O hash da senha fica
// de fora de propósito.
type respostaUsuario struct {
	ID    int64  `json:"id"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

func novaRespostaUsuario(u repositorio.Usuario) respostaUsuario {
	return respostaUsuario{ID: u.ID, Nome: u.Nome, Email: u.Email}
}

func (r rotasAutenticacao) cadastrar(c *gin.Context) {
	var corpo struct {
		Nome  string `json:"nome"`
		Email string `json:"email"`
		Senha string `json:"senha"`
	}
	if !lerJSON(c, &corpo) {
		return
	}
	usuario, err := r.servico.Cadastrar(c.Request.Context(), corpo.Nome, corpo.Email, corpo.Senha)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, novaRespostaUsuario(usuario))
}

func (r rotasAutenticacao) entrar(c *gin.Context) {
	var corpo struct {
		Email string `json:"email"`
		Senha string `json:"senha"`
	}
	if !lerJSON(c, &corpo) {
		return
	}
	token, usuario, err := r.servico.Entrar(c.Request.Context(), corpo.Email, corpo.Senha)
	if err != nil {
		responderErro(c, err)
		return
	}
	r.definirCookie(c, token, int(autenticacao.DuracaoSessao/time.Second))
	c.JSON(http.StatusOK, novaRespostaUsuario(usuario))
}

func (r rotasAutenticacao) sair(c *gin.Context) {
	if token, err := c.Cookie(nomeCookieSessao); err == nil {
		if err := r.servico.Sair(c.Request.Context(), token); err != nil {
			responderErro(c, err)
			return
		}
	}
	r.definirCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

func (r rotasAutenticacao) usuarioAtual(c *gin.Context) {
	c.JSON(http.StatusOK, novaRespostaUsuario(usuarioLogado(c)))
}

// exigirSessao bloqueia quem não está logado e guarda o usuário no contexto.
func (r rotasAutenticacao) exigirSessao(c *gin.Context) {
	token, err := c.Cookie(nomeCookieSessao)
	if err != nil {
		responderErro(c, autenticacao.ErrSessaoInvalida)
		return
	}
	usuario, err := r.servico.UsuarioDaSessao(c.Request.Context(), token)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.Set(chaveUsuario, usuario)
}

// usuarioLogado só pode ser usada em rotas protegidas por exigirSessao.
func usuarioLogado(c *gin.Context) repositorio.Usuario {
	return c.MustGet(chaveUsuario).(repositorio.Usuario)
}

func (r rotasAutenticacao) definirCookie(c *gin.Context, valor string, duracaoSegundos int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     nomeCookieSessao,
		Value:    valor,
		Path:     "/",
		MaxAge:   duracaoSegundos,
		HttpOnly: true, // o JavaScript da página não consegue ler
		Secure:   r.cookieSeguro,
		SameSite: http.SameSiteLaxMode,
	})
}

func lerJSON(c *gin.Context, destino any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, tamanhoMaximoCorpo)
	if err := c.ShouldBindJSON(destino); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"erro": "o corpo da requisição não é um JSON válido"})
		return false
	}
	return true
}

// responderErro traduz os erros das regras de negócio para HTTP. Os inesperados
// vão só para o log, para não expor detalhes internos.
func responderErro(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	var validacao autenticacao.ErroValidacao
	switch {
	case errors.As(err, &validacao):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, autenticacao.ErrCredenciaisInvalidas), errors.Is(err, autenticacao.ErrSessaoInvalida):
		status = http.StatusUnauthorized
	case errors.Is(err, autenticacao.ErrCadastroFechado):
		status = http.StatusForbidden
	case errors.Is(err, autenticacao.ErrEmailEmUso):
		status = http.StatusConflict
	}
	mensagem := err.Error()
	if status == http.StatusInternalServerError {
		slog.Error("erro inesperado", "rota", c.FullPath(), "erro", err)
		mensagem = "erro interno, tente novamente"
	}
	c.AbortWithStatusJSON(status, gin.H{"erro": mensagem})
}
