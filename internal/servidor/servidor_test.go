package servidor

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type bancoFalso struct{ err error }

func (b bancoFalso) Ping(context.Context) error { return b.err }

func TestRotas(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bancoFora := errors.New("detalhes sigilosos da conexão")

	casos := []struct {
		nome           string
		caminho        string
		erroBanco      error
		statusEsperado int
		corpoEsperado  string
	}{
		{"saúde", "/health", nil, http.StatusOK, `{"status":"healthy"}`},
		{"saúde não depende do banco", "/health", bancoFora, http.StatusOK, `{"status":"healthy"}`},
		{"pronta", "/ready", nil, http.StatusOK, `{"status":"ready"}`},
		{"indisponível com o banco fora", "/ready", bancoFora, http.StatusServiceUnavailable, `{"status":"unavailable"}`},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			roteador, err := NovoRoteador(bancoFalso{err: caso.erroBanco}, nil, true)
			if err != nil {
				t.Fatalf("NovoRoteador() erro = %v", err)
			}
			resposta := httptest.NewRecorder()
			roteador.ServeHTTP(resposta, httptest.NewRequest(http.MethodGet, caso.caminho, nil))

			if resposta.Code != caso.statusEsperado {
				t.Errorf("status = %d, esperado %d", resposta.Code, caso.statusEsperado)
			}
			if corpo := strings.TrimSpace(resposta.Body.String()); corpo != caso.corpoEsperado {
				t.Errorf("corpo = %s, esperado %s", corpo, caso.corpoEsperado)
			}
		})
	}
}

func TestExecutarFalhaComPortaOcupada(t *testing.T) {
	listener := abrirPorta(t)
	defer listener.Close()

	if err := Executar(context.Background(), listener.Addr().String(), http.NotFoundHandler()); err == nil {
		t.Fatal("Executar() deveria retornar erro")
	}
}

func TestEncerramentoEsperaRequisicaoEmAndamento(t *testing.T) {
	iniciada, liberar := make(chan struct{}), make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(iniciada)
		<-liberar
		w.WriteHeader(http.StatusNoContent)
	})

	listener := abrirPorta(t)
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	servidorEncerrado := make(chan error, 1)
	go func() { servidorEncerrado <- servir(ctx, listener, handler) }()

	status := make(chan int, 1)
	go func() {
		resposta, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			status <- 0
			return
		}
		resposta.Body.Close()
		status <- resposta.StatusCode
	}()

	<-iniciada
	cancelar()
	select {
	case err := <-servidorEncerrado:
		t.Fatalf("o servidor parou antes de a requisição terminar: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(liberar)
	if obtido := <-status; obtido != http.StatusNoContent {
		t.Errorf("status = %d, esperado %d", obtido, http.StatusNoContent)
	}
	if err := <-servidorEncerrado; err != nil {
		t.Errorf("servir() erro = %v, esperado nil", err)
	}
}

func abrirPorta(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("abrir porta: %v", err)
	}
	return listener
}
