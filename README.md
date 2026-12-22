# Carteira Virtual

[![CI](https://github.com/joaoao1/carteira-virtual/actions/workflows/ci.yml/badge.svg)](https://github.com/joaoao1/carteira-virtual/actions/workflows/ci.yml)

Organize a vida financeira em um só lugar: uma planilha de controle em
forma de sistema, com movimentações, metas e investimentos. O sistema apenas
registra as movimentações; ele não transfere dinheiro de verdade.

> Em desenvolvimento: o modelo de dados e a autenticação estão prontos. A seguir
> vêm os endpoints financeiros e o front-end.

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
| POST   | `/api/usuarios` | Cria um usuário (`nome`, `email`, `senha`)        |
| POST   | `/api/sessao`   | Faz login (`email`, `senha`) e grava o cookie     |
| GET    | `/api/sessao`   | Mostra o usuário logado                           |
| DELETE | `/api/sessao`   | Faz logout                                        |

Os erros vêm no formato `{"erro": "mensagem"}`.

## Autenticação

- O login cria uma sessão de 7 dias em um cookie `HttpOnly`, que o JavaScript da
  página não consegue ler. O logout invalida a sessão no servidor.
- As senhas são protegidas com Argon2id, e o banco guarda apenas o hash do token.
- Alterações disparadas por outros sites são recusadas (proteção contra CSRF).
- `CADASTRO_ABERTO=false` impede novos cadastros sem afetar quem já tem usuário.
- `COOKIE_SEGURO=false` serve só para desenvolvimento local sem HTTPS.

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
internal/autenticacao/  cadastro, senhas e sessões
internal/config/     configurações por variáveis de ambiente
internal/banco/      conexão, migrations, consultas SQL e código gerado
internal/servidor/   servidor HTTP, rotas e handlers
migrations/          esquema do banco, em ordem
```

## Roteiro

- [x] Fundação: configuração, conexão com o banco, encerramento gracioso e CI
- [x] Modelagem de dados e migrations
- [x] Cadastro e login
- [ ] API de contas, categorias e transações
- [ ] Primeira versão do front-end: saldos, lançamentos e extrato
- [ ] Metas, investimentos e painel com gráficos
- [ ] Orçamentos e importação de planilha
- [ ] Publicação
