// Package servidor expõe a aplicação via HTTP.
package servidor

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const tempoLimiteProntidao = 2 * time.Second

// Banco informa se o banco de dados está acessível. *pgxpool.Pool implementa
// esta interface.
type Banco interface {
	Ping(ctx context.Context) error
}

// NovoRoteador registra os middlewares e as rotas da API.
func NovoRoteador(banco Banco) (*gin.Engine, error) {
	roteador := gin.New()
	roteador.Use(gin.Logger(), gin.Recovery())

	// Ainda não há proxy reverso: ignora os cabeçalhos de IP do cliente, que
	// podem ser forjados.
	if err := roteador.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("configurar proxies confiáveis: %w", err)
	}

	roteador.GET("/health", saude)
	roteador.GET("/ready", prontidao(banco))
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
