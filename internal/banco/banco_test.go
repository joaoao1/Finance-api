package banco

import (
	"context"
	"crypto/rand"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joaoao1/carteira-virtual/internal/banco/repositorio"
)

// Códigos de erro do PostgreSQL.
const (
	violacaoChaveEstrangeira = "23503"
	violacaoUnicidade        = "23505"
	violacaoCheck            = "23514"
)

// criarBancoVazio cria um banco exclusivo para o teste e o apaga no final.
func criarBancoVazio(t *testing.T) string {
	t.Helper()
	urlServidor := os.Getenv("TESTE_URL_BANCO")
	if urlServidor == "" {
		t.Skip("TESTE_URL_BANCO não definida; veja o README")
	}
	ctx := context.Background()
	conexao, err := pgx.Connect(ctx, urlServidor)
	if err != nil {
		t.Fatalf("conectar ao servidor de teste: %v", err)
	}
	t.Cleanup(func() { conexao.Close(ctx) })

	nome := "teste_" + strings.ToLower(rand.Text())
	if _, err := conexao.Exec(ctx, "CREATE DATABASE "+nome); err != nil {
		t.Fatalf("criar banco de teste: %v", err)
	}
	t.Cleanup(func() {
		if _, err := conexao.Exec(ctx, "DROP DATABASE "+nome+" WITH (FORCE)"); err != nil {
			t.Errorf("apagar banco de teste: %v", err)
		}
	})

	u, err := url.Parse(urlServidor)
	if err != nil {
		t.Fatalf("interpretar TESTE_URL_BANCO: %v", err)
	}
	u.Path = "/" + nome
	return u.String()
}

func criarBancoMigrado(t *testing.T) *pgxpool.Pool {
	t.Helper()
	urlBanco := criarBancoVazio(t)
	migrador, err := NovoMigrador(urlBanco)
	if err != nil {
		t.Fatalf("NovoMigrador() erro = %v", err)
	}
	defer migrador.Close()
	if _, err := migrador.Up(context.Background()); err != nil {
		t.Fatalf("aplicar migrations: %v", err)
	}
	pool, err := Conectar(context.Background(), urlBanco)
	if err != nil {
		t.Fatalf("Conectar() erro = %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestMigrationsVaoEVoltam(t *testing.T) {
	ctx := context.Background()
	migrador, err := NovoMigrador(criarBancoVazio(t))
	if err != nil {
		t.Fatalf("NovoMigrador() erro = %v", err)
	}
	defer migrador.Close()

	if _, err := migrador.Up(ctx); err != nil {
		t.Fatalf("aplicar: %v", err)
	}
	if _, err := migrador.DownTo(ctx, 0); err != nil {
		t.Fatalf("desfazer: %v", err)
	}
	// Reaplicar só funciona se a volta tiver removido tudo.
	if _, err := migrador.Up(ctx); err != nil {
		t.Fatalf("reaplicar: %v", err)
	}
}

// cenario tem dois usuários, para verificar o isolamento entre eles.
type cenario struct {
	pool                    *pgxpool.Pool
	repo                    *repositorio.Queries
	usuario, outroUsuario   int64
	corrente, investimento  int64
	contaDoOutro            int64
	salario, mercado        int64
	categoriaDespesaDoOutro int64
}

func montarCenario(t *testing.T) cenario {
	t.Helper()
	ctx := context.Background()
	pool := criarBancoMigrado(t)
	repo := repositorio.New(pool)

	usuario := func(nome, email string) int64 {
		u, err := repo.CriarUsuario(ctx, repositorio.CriarUsuarioParams{Nome: nome, Email: email, SenhaHash: "hash"})
		if err != nil {
			t.Fatalf("criar usuário: %v", err)
		}
		return u.ID
	}
	conta := func(dono int64, nome, tipo string, saldo int64) int64 {
		c, err := repo.CriarConta(ctx, repositorio.CriarContaParams{
			UsuarioID: dono, Nome: nome, Tipo: tipo, SaldoInicialCentavos: saldo,
		})
		if err != nil {
			t.Fatalf("criar conta: %v", err)
		}
		return c.ID
	}
	categoria := func(dono int64, nome, tipo string) int64 {
		c, err := repo.CriarCategoria(ctx, repositorio.CriarCategoriaParams{UsuarioID: dono, Nome: nome, Tipo: tipo})
		if err != nil {
			t.Fatalf("criar categoria: %v", err)
		}
		return c.ID
	}

	c := cenario{pool: pool, repo: repo}
	c.usuario = usuario("Ana", "ana@example.com")
	c.outroUsuario = usuario("Bia", "bia@example.com")
	c.corrente = conta(c.usuario, "Banco", "corrente", 100_00)
	c.investimento = conta(c.usuario, "CDB", "investimento", 0)
	c.contaDoOutro = conta(c.outroUsuario, "Banco", "corrente", 0)
	c.salario = categoria(c.usuario, "Salário", "receita")
	c.mercado = categoria(c.usuario, "Mercado", "despesa")
	c.categoriaDespesaDoOutro = categoria(c.outroUsuario, "Mercado", "despesa")
	return c
}

func dia(d int) time.Time { return time.Date(2026, time.January, d, 0, 0, 0, 0, time.UTC) }

func TestRegrasDasTransacoes(t *testing.T) {
	c := montarCenario(t)

	casos := []struct {
		nome         string
		transacao    repositorio.CriarTransacaoParams
		erroEsperado string // vazio quando a transação é válida
	}{
		{"receita", repositorio.CriarTransacaoParams{Tipo: "receita", ValorCentavos: 1, CategoriaID: &c.salario}, ""},
		{"despesa sem categoria", repositorio.CriarTransacaoParams{Tipo: "despesa", ValorCentavos: 1}, ""},
		{"transferência", repositorio.CriarTransacaoParams{Tipo: "transferencia", ValorCentavos: 1, ContaDestinoID: &c.investimento}, ""},
		{"rendimento negativo", repositorio.CriarTransacaoParams{Tipo: "rendimento", ValorCentavos: -1}, ""},

		{"tipo desconhecido", repositorio.CriarTransacaoParams{Tipo: "pix", ValorCentavos: 1}, violacaoCheck},
		{"despesa negativa", repositorio.CriarTransacaoParams{Tipo: "despesa", ValorCentavos: -1}, violacaoCheck},
		{"receita zerada", repositorio.CriarTransacaoParams{Tipo: "receita", ValorCentavos: 0}, violacaoCheck},
		{"rendimento zerado", repositorio.CriarTransacaoParams{Tipo: "rendimento", ValorCentavos: 0}, violacaoCheck},
		{"transferência sem destino", repositorio.CriarTransacaoParams{Tipo: "transferencia", ValorCentavos: 1}, violacaoCheck},
		{"transferência para a mesma conta", repositorio.CriarTransacaoParams{Tipo: "transferencia", ValorCentavos: 1, ContaDestinoID: &c.corrente}, violacaoCheck},
		{"despesa com destino", repositorio.CriarTransacaoParams{Tipo: "despesa", ValorCentavos: 1, ContaDestinoID: &c.investimento}, violacaoCheck},
		{"despesa com categoria de receita", repositorio.CriarTransacaoParams{Tipo: "despesa", ValorCentavos: 1, CategoriaID: &c.salario}, violacaoChaveEstrangeira},
		{"rendimento com categoria", repositorio.CriarTransacaoParams{Tipo: "rendimento", ValorCentavos: 1, CategoriaID: &c.salario}, violacaoChaveEstrangeira},
		{"conta de outro usuário", repositorio.CriarTransacaoParams{Tipo: "receita", ValorCentavos: 1, ContaID: c.contaDoOutro}, violacaoChaveEstrangeira},
		{"destino de outro usuário", repositorio.CriarTransacaoParams{Tipo: "transferencia", ValorCentavos: 1, ContaDestinoID: &c.contaDoOutro}, violacaoChaveEstrangeira},
		{"categoria de outro usuário", repositorio.CriarTransacaoParams{Tipo: "despesa", ValorCentavos: 1, CategoriaID: &c.categoriaDespesaDoOutro}, violacaoChaveEstrangeira},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			tr := caso.transacao
			tr.UsuarioID, tr.Data = c.usuario, dia(1)
			if tr.ContaID == 0 {
				tr.ContaID = c.corrente
			}
			_, err := c.repo.CriarTransacao(context.Background(), tr)
			verificarCodigo(t, err, caso.erroEsperado)
		})
	}
}

func TestContaComTransacoesNaoPodeSerApagada(t *testing.T) {
	c := montarCenario(t)
	ctx := context.Background()
	c.lancar(t, repositorio.CriarTransacaoParams{Tipo: "receita", ValorCentavos: 1, ContaID: c.corrente, Data: dia(1)})

	_, err := c.pool.Exec(ctx, "DELETE FROM contas WHERE id = $1", c.corrente)
	verificarCodigo(t, err, violacaoChaveEstrangeira)
}

func TestEmailUnicoSemDiferenciarMaiusculas(t *testing.T) {
	c := montarCenario(t)
	ctx := context.Background()

	_, err := c.repo.CriarUsuario(ctx, repositorio.CriarUsuarioParams{Nome: "Ana 2", Email: "ANA@example.com", SenhaHash: "hash"})
	verificarCodigo(t, err, violacaoUnicidade)

	encontrado, err := c.repo.BuscarUsuarioPorEmail(ctx, "Ana@Example.com")
	if err != nil {
		t.Fatalf("BuscarUsuarioPorEmail() erro = %v", err)
	}
	if encontrado.ID != c.usuario {
		t.Errorf("usuário = %d, esperado %d", encontrado.ID, c.usuario)
	}
}

func TestSaldoEExtrato(t *testing.T) {
	c := montarCenario(t)
	ctx := context.Background()

	// Corrente começa com R$ 100,00 e o investimento com zero.
	c.lancar(t, repositorio.CriarTransacaoParams{Tipo: "receita", ValorCentavos: 1000_00, ContaID: c.corrente, Data: dia(5)})
	c.lancar(t, repositorio.CriarTransacaoParams{Tipo: "despesa", ValorCentavos: 200_00, ContaID: c.corrente, Data: dia(6)})
	c.lancar(t, repositorio.CriarTransacaoParams{Tipo: "transferencia", ValorCentavos: 500_00, ContaID: c.corrente, ContaDestinoID: &c.investimento, Data: dia(7)})
	c.lancar(t, repositorio.CriarTransacaoParams{Tipo: "rendimento", ValorCentavos: 50_00, ContaID: c.investimento, Data: dia(8)})
	c.lancar(t, repositorio.CriarTransacaoParams{Tipo: "rendimento", ValorCentavos: -20_00, ContaID: c.investimento, Data: dia(9)})
	c.lancar(t, repositorio.CriarTransacaoParams{Tipo: "despesa", ValorCentavos: 99_00, ContaID: c.corrente, Data: dia(20)})

	// A despesa do dia 20 ainda é futura no dia 10.
	contas, err := c.repo.ListarContasComSaldo(ctx, repositorio.ListarContasComSaldoParams{UsuarioID: c.usuario, Ate: dia(10)})
	if err != nil {
		t.Fatalf("ListarContasComSaldo() erro = %v", err)
	}
	if len(contas) != 2 {
		t.Fatalf("contas = %d, esperado 2 (sem as do outro usuário)", len(contas))
	}
	esperado := map[int64]int64{c.corrente: 400_00, c.investimento: 530_00}
	for _, conta := range contas {
		if conta.SaldoCentavos != esperado[conta.Conta.ID] {
			t.Errorf("saldo de %s = %d, esperado %d", conta.Conta.Nome, conta.SaldoCentavos, esperado[conta.Conta.ID])
		}
	}

	extrato, err := c.repo.ListarTransacoes(ctx, repositorio.ListarTransacoesParams{
		UsuarioID: c.usuario, Inicio: dia(5), Fim: dia(9), Limite: 2, Deslocamento: 1,
	})
	if err != nil {
		t.Fatalf("ListarTransacoes() erro = %v", err)
	}
	if len(extrato) != 2 || !extrato[0].Data.Equal(dia(8)) || !extrato[1].Data.Equal(dia(7)) {
		t.Errorf("extrato = %+v, esperado os dias 8 e 7", extrato)
	}
}

func TestListarCategoriasSoDoUsuario(t *testing.T) {
	c := montarCenario(t)
	categorias, err := c.repo.ListarCategorias(context.Background(), c.usuario)
	if err != nil {
		t.Fatalf("ListarCategorias() erro = %v", err)
	}
	if len(categorias) != 2 || categorias[0].ID != c.mercado || categorias[1].ID != c.salario {
		t.Errorf("categorias = %+v, esperado Mercado e Salário do usuário", categorias)
	}
}

func (c cenario) lancar(t *testing.T, tr repositorio.CriarTransacaoParams) {
	t.Helper()
	tr.UsuarioID = c.usuario
	if _, err := c.repo.CriarTransacao(context.Background(), tr); err != nil {
		t.Fatalf("criar transação: %v", err)
	}
}

func verificarCodigo(t *testing.T, err error, esperado string) {
	t.Helper()
	if esperado == "" {
		if err != nil {
			t.Errorf("erro inesperado: %v", err)
		}
		return
	}
	var erroPg *pgconn.PgError
	if !errors.As(err, &erroPg) || erroPg.Code != esperado {
		t.Errorf("erro = %v, esperado código %s", err, esperado)
	}
}
