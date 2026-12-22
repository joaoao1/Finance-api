package servidor

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const tempoLimiteEncerramento = 10 * time.Second

// Executar atende requisições HTTP no endereço informado até o ctx ser
// cancelado e, então, espera as requisições em andamento terminarem.
func Executar(ctx context.Context, endereco string, handler http.Handler) error {
	listener, err := net.Listen("tcp", endereco)
	if err != nil {
		return fmt.Errorf("abrir porta: %w", err)
	}
	return servir(ctx, listener, handler)
}

func servir(ctx context.Context, listener net.Listener, handler http.Handler) error {
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	erroServidor := make(chan error, 1)
	go func() { erroServidor <- srv.Serve(listener) }()
	slog.Info("servidor iniciado", "endereco", listener.Addr().String())

	select {
	case err := <-erroServidor:
		return fmt.Errorf("servir requisições: %w", err)
	case <-ctx.Done():
	}

	slog.Info("encerrando servidor")
	// O ctx já foi cancelado, então o encerramento precisa de um prazo próprio.
	ctxEncerramento, cancelar := context.WithTimeout(context.Background(), tempoLimiteEncerramento)
	defer cancelar()
	if err := srv.Shutdown(ctxEncerramento); err != nil {
		return fmt.Errorf("encerrar servidor: %w", err)
	}
	return nil
}
