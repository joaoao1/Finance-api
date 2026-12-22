package servidor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joaoao1/carteira-virtual/internal/autenticacao"
	"github.com/joaoao1/carteira-virtual/internal/banco/bancoteste"
	"github.com/joaoao1/carteira-virtual/internal/banco/repositorio"
)

const (
	cadastroAna = `{"nome":"Ana","email":"ana@example.com","senha":"senha-bem-longa"}`
	loginAna    = `{"email":"ANA@example.com","senha":"senha-bem-longa"}`
)

func novaAPI(t *testing.T, pool *pgxpool.Pool, cadastroAberto bool) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	servico := autenticacao.NovoServico(repositorio.New(pool), cadastroAberto)
	roteador, err := NovoRoteador(pool, servico, true)
	if err != nil {
		t.Fatalf("NovoRoteador() erro = %v", err)
	}
	return roteador
}

func requisitar(t *testing.T, api http.Handler, metodo, caminho, corpo string, cookie *http.Cookie, statusEsperado int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resposta := httptest.NewRecorder()
	api.ServeHTTP(resposta, req)
	if resposta.Code != statusEsperado {
		t.Fatalf("%s %s: status = %d, esperado %d; corpo: %s", metodo, caminho, resposta.Code, statusEsperado, resposta.Body)
	}
	return resposta
}

func TestCicloDaSessao(t *testing.T) {
	pool := bancoteste.Migrado(t)
	api := novaAPI(t, pool, true)

	cadastro := requisitar(t, api, "POST", "/api/usuarios", cadastroAna, nil, http.StatusCreated)
	if strings.Contains(cadastro.Body.String(), "senha") || strings.Contains(cadastro.Body.String(), "argon2") {
		t.Errorf("a resposta expõe a senha: %s", cadastro.Body)
	}
	requisitar(t, api, "GET", "/api/sessao", "", nil, http.StatusUnauthorized)

	login := requisitar(t, api, "POST", "/api/sessao", loginAna, nil, http.StatusOK)
	cookies := login.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %v, esperado 1", cookies)
	}
	cookie := cookies[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge <= 0 {
		t.Errorf("cookie sem as proteções esperadas: %v", cookie)
	}

	// O banco não pode guardar o token em si.
	var guardado bool
	err := pool.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM sessoes WHERE token_hash = convert_to($1, 'UTF8'))", cookie.Value).Scan(&guardado)
	if err != nil || guardado {
		t.Errorf("token guardado em texto puro = %v, erro = %v", guardado, err)
	}

	atual := requisitar(t, api, "GET", "/api/sessao", "", cookie, http.StatusOK)
	if !strings.Contains(atual.Body.String(), `"email":"ana@example.com"`) {
		t.Errorf("usuário atual = %s", atual.Body)
	}

	requisitar(t, api, "DELETE", "/api/sessao", "", cookie, http.StatusNoContent)
	// O cookie antigo deixa de valer no servidor, mesmo que alguém o tenha copiado.
	requisitar(t, api, "GET", "/api/sessao", "", cookie, http.StatusUnauthorized)
}

func TestSessaoExpirada(t *testing.T) {
	pool := bancoteste.Migrado(t)
	api := novaAPI(t, pool, true)
	requisitar(t, api, "POST", "/api/usuarios", cadastroAna, nil, http.StatusCreated)
	cookie := requisitar(t, api, "POST", "/api/sessao", loginAna, nil, http.StatusOK).Result().Cookies()[0]

	if _, err := pool.Exec(context.Background(), "UPDATE sessoes SET expira_em = now()"); err != nil {
		t.Fatalf("expirar sessão: %v", err)
	}
	requisitar(t, api, "GET", "/api/sessao", "", cookie, http.StatusUnauthorized)

	// Um novo login remove as sessões vencidas.
	requisitar(t, api, "POST", "/api/sessao", loginAna, nil, http.StatusOK)
	var total int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM sessoes").Scan(&total); err != nil || total != 1 {
		t.Errorf("sessões = %d, erro = %v, esperado 1", total, err)
	}
}

func TestLoginRecusadoNaoRevelaOMotivo(t *testing.T) {
	api := novaAPI(t, bancoteste.Migrado(t), true)
	requisitar(t, api, "POST", "/api/usuarios", cadastroAna, nil, http.StatusCreated)

	senhaErrada := requisitar(t, api, "POST", "/api/sessao", `{"email":"ana@example.com","senha":"errada"}`, nil, http.StatusUnauthorized)
	semUsuario := requisitar(t, api, "POST", "/api/sessao", `{"email":"bia@example.com","senha":"errada"}`, nil, http.StatusUnauthorized)
	if senhaErrada.Body.String() != semUsuario.Body.String() {
		t.Errorf("respostas diferentes: %s e %s", senhaErrada.Body, semUsuario.Body)
	}
}

func TestCadastroRecusado(t *testing.T) {
	pool := bancoteste.Migrado(t)
	api := novaAPI(t, pool, true)
	requisitar(t, api, "POST", "/api/usuarios", cadastroAna, nil, http.StatusCreated)

	casos := []struct {
		nome, corpo string
		status      int
	}{
		{"e-mail repetido", strings.Replace(cadastroAna, "ana@", "ANA@", 1), http.StatusConflict},
		{"JSON inválido", `{`, http.StatusBadRequest},
		{"corpo grande demais", `{"nome":"` + strings.Repeat("a", tamanhoMaximoCorpo) + `"}`, http.StatusBadRequest},
		{"sem nome", `{"nome":" ","email":"b@example.com","senha":"senha-bem-longa"}`, http.StatusUnprocessableEntity},
		{"nome com caractere nulo", `{"nome":"a\u0000b","email":"b@example.com","senha":"senha-bem-longa"}`, http.StatusUnprocessableEntity},
		{"e-mail inválido", `{"nome":"Bia","email":"bia","senha":"senha-bem-longa"}`, http.StatusUnprocessableEntity},
		{"e-mail com nome", `{"nome":"Bia","email":"Bia <b@example.com>","senha":"senha-bem-longa"}`, http.StatusUnprocessableEntity},
		{"senha curta", `{"nome":"Bia","email":"b@example.com","senha":"curta"}`, http.StatusUnprocessableEntity},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			requisitar(t, api, "POST", "/api/usuarios", caso.corpo, nil, caso.status)
		})
	}

	t.Run("cadastro fechado ainda permite login", func(t *testing.T) {
		fechada := novaAPI(t, pool, false)
		requisitar(t, fechada, "POST", "/api/usuarios", strings.Replace(cadastroAna, "ana@", "bia@", 1), nil, http.StatusForbidden)
		requisitar(t, fechada, "POST", "/api/sessao", loginAna, nil, http.StatusOK)
	})
}

func TestBloqueiaRequisicaoDeOutroSite(t *testing.T) {
	api := novaAPI(t, bancoteste.Migrado(t), true)
	for site, esperado := range map[string]int{"cross-site": http.StatusForbidden, "same-origin": http.StatusCreated} {
		req := httptest.NewRequest("POST", "/api/usuarios", strings.NewReader(cadastroAna))
		req.Header.Set("Sec-Fetch-Site", site)
		resposta := httptest.NewRecorder()
		api.ServeHTTP(resposta, req)
		if resposta.Code != esperado {
			t.Errorf("%s: status = %d, esperado %d", site, resposta.Code, esperado)
		}
	}
}
