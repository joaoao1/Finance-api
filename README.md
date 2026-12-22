# Carteira Virtual

[![CI](https://github.com/joaoao1/carteira-virtual/actions/workflows/ci.yml/badge.svg)](https://github.com/joaoao1/carteira-virtual/actions/workflows/ci.yml)

Sistema para organizar a vida financeira: uma planilha de controle em
forma de sistema, com movimentações, metas e investimentos. O sistema apenas
registra as movimentações; ele não transfere dinheiro de verdade.

> Em desenvolvimento: a fundação e o modelo de dados estão prontos. A seguir vêm
> a autenticação, os endpoints financeiros e o front-end.

## Tecnologias

- Go e [Gin](https://github.com/gin-gonic/gin)
- PostgreSQL 17 com [pgx](https://github.com/jackc/pgx)
- [goose](https://github.com/pressly/goose) para migrations e [sqlc](https://sqlc.dev) para gerar código Go a partir de SQL
- Docker Compose para o banco local
- GitHub Actions para CI
- React e TypeScript no front-end (planejado)

## Como rodar

Requisitos: Go (versão no `go.mod`) e Docker.

```sh
cp .env.example .env          # depois defina sua senha
docker compose up -d --wait   # inicia o PostgreSQL
go run ./cmd/migrar up        # cria as tabelas
go run ./cmd/api
```

## Endpoints

| Método | Caminho   | Descrição                                               |
|--------|-----------|---------------------------------------------------------|
| GET    | `/health` | O processo está rodando                                 |
| GET    | `/ready`  | A API consegue acessar o banco (`503` se não conseguir) |

## Modelo de dados

```mermaid
erDiagram
    usuarios ||--o{ contas : possui
    usuarios ||--o{ categorias : possui
    usuarios ||--o{ transacoes : registra
    contas ||--o{ transacoes : movimenta
    categorias |o--o{ transacoes : classifica
```

- Valores são inteiros em centavos, para evitar erros de arredondamento.
- O saldo é calculado a partir das transações, e não armazenado.
- O tipo da transação (`receita`, `despesa`, `transferencia` ou `rendimento`)
  define se o dinheiro entra ou sai. Só o rendimento pode ser negativo.
- Aplicar em um investimento é uma transferência, então não aparece como gasto.
- O próprio banco impede que uma transação use a conta ou a categoria de outro usuário.

## Migrations e consultas

```sh
go run ./cmd/migrar status   # mostra a situação de cada migration
go run ./cmd/migrar down     # desfaz a última (apaga os dados das tabelas removidas)
```

As consultas ficam em `internal/banco/consultas`. Depois de alterar uma consulta
ou migration, gere o código de novo com o [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html) 1.31.1:

```sh
sqlc generate
```

## Testes

Os testes do banco usam um PostgreSQL descartável, separado dos seus dados. Sem
a variável `TESTE_URL_BANCO`, eles são ignorados.

```sh
docker compose --profile teste up -d --wait db-teste

# Linux, macOS ou Git Bash
export TESTE_URL_BANCO='postgres://teste:teste@localhost:5433/teste?sslmode=disable'
# PowerShell
$env:TESTE_URL_BANCO = 'postgres://teste:teste@localhost:5433/teste?sslmode=disable'

go test ./...
```

## Estrutura

```
cmd/api/             ponto de entrada da API
cmd/migrar/          comando que aplica as migrations
internal/config/     configurações por variáveis de ambiente
internal/banco/      conexão, migrations, consultas SQL e código gerado
internal/servidor/   servidor HTTP, rotas e handlers
migrations/          esquema do banco, em ordem
```

## Roteiro

- [x] Fundação: configuração, conexão com o banco, encerramento gracioso e CI
- [x] Modelagem de dados e migrations
- [ ] Cadastro e login
- [ ] API de contas, categorias e transações
- [ ] Primeira versão do front-end: saldos, lançamentos e extrato
- [ ] Metas, investimentos e painel com gráficos
- [ ] Orçamentos e importação de planilha
- [ ] Publicação
