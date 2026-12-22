# Finance API

[![CI](https://github.com/joaoao1/Finance-api/actions/workflows/ci.yml/badge.svg)](https://github.com/joaoao1/Finance-api/actions/workflows/ci.yml)

API REST para gestão de finanças pessoais, feita com Go e PostgreSQL.

> Em desenvolvimento: a fundação está pronta e as funcionalidades financeiras vêm a seguir.

## Tecnologias

- Go e [Gin](https://github.com/gin-gonic/gin)
- PostgreSQL 17 com [pgx](https://github.com/jackc/pgx)
- Docker Compose para o banco local
- GitHub Actions para CI

## Como rodar

Requisitos: Go (versão no `go.mod`) e Docker.

```sh
cp .env.example .env          # depois defina sua senha
docker compose up -d --wait   # inicia o PostgreSQL
go run ./cmd/api
```

## Endpoints

| Método | Caminho   | Descrição                                               |
|--------|-----------|---------------------------------------------------------|
| GET    | `/health` | O processo está rodando                                 |
| GET    | `/ready`  | A API consegue acessar o banco (`503` se não conseguir) |

## Testes

```sh
go test ./...
```

## Estrutura

```
cmd/api/             ponto de entrada
internal/config/     configurações por variáveis de ambiente
internal/banco/      pool de conexões com o PostgreSQL
internal/servidor/   servidor HTTP, rotas e handlers
```

## Roteiro

- [x] Fundação: configuração, conexão com o banco, encerramento gracioso e CI
- [ ] Modelagem de dados e migrations
- [ ] Autenticação
- [ ] Contas, categorias e transações
- [ ] Resumo mensal, gastos por categoria e orçamentos
