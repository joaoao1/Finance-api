// Package servidor expõe a aplicação via HTTP.
package servidor

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/joaoao1/carteira-virtual/internal/autenticacao"
)

const (
	tempoLimiteProntidao = 2 * time.Second
	tamanhoMaximoCorpo   = 64 << 10 // 64 KiB
)

// Banco informa se o banco de dados está acessível. *pgxpool.Pool implementa
// esta interface.
type Banco interface {
	Ping(ctx context.Context) error
}

// NovoRoteador registra os middlewares e as rotas da API. O cookieSeguro restringe
// o cookie de sessão a conexões HTTPS.
func NovoRoteador(banco Banco, servico *autenticacao.Servico, cookieSeguro bool) (*gin.Engine, error) {
	roteador := gin.New()
	roteador.Use(gin.Logger(), gin.Recovery())

	// Ainda não há proxy reverso: ignora os cabeçalhos de IP do cliente, que
	// podem ser forjados.
	if err := roteador.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("configurar proxies confiáveis: %w", err)
	}

	roteador.GET("/health", saude)
	roteador.GET("/ready", prontidao(banco))

	auth := rotasAutenticacao{servico: servico, cookieSeguro: cookieSeguro}
	api := roteador.Group("/api", semCache, bloquearOutrosSites())
	api.POST("/usuarios", auth.cadastrar)
	api.POST("/sessao", auth.entrar)
	api.DELETE("/sessao", auth.sair)

	protegidas := api.Group("", auth.exigirSessao)
	protegidas.GET("/sessao", auth.usuarioAtual)
	return roteador, nil
}

// saude informa que o processo está rodando, sem verificar dependências.
func saude(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

// prontidao informa se a API pode atender requisições, o que exige o banco.
func prontidao(banco Banco) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancelar := context.WithTimeout(c.Request.Context(), tempoLimiteProntidao)
		defer cancelar()

		if err := banco.Ping(ctx); err != nil {
			// A causa vai só para o log, para não expor detalhes internos.
			slog.Error("banco de dados inacessível", "erro", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}

// semCache impede que dados pessoais fiquem guardados no navegador ou em proxies.
func semCache(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
}

// bloquearOutrosSites recusa alterações disparadas por páginas de outros sites,
// que o navegador poderia enviar com o cookie do usuário (ataque CSRF).
func bloquearOutrosSites() gin.HandlerFunc {
	protecao := http.NewCrossOriginProtection()
	return func(c *gin.Context) {
		if err := protecao.Check(c.Request); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"erro": "requisição de outro site bloqueada"})
		}
	}
}
