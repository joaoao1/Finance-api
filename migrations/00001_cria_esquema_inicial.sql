-- +goose Up

-- +goose StatementBegin
CREATE FUNCTION definir_atualizado_em() RETURNS trigger AS $$
BEGIN
    NEW.atualizado_em := now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TABLE usuarios (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nome          TEXT NOT NULL CHECK (btrim(nome) <> ''),
    email         TEXT NOT NULL CHECK (btrim(email) <> ''),
    senha_hash    TEXT NOT NULL,
    criado_em     TIMESTAMPTZ NOT NULL DEFAULT now(),
    atualizado_em TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX usuarios_email_unico ON usuarios (lower(email));

CREATE TABLE contas (
    id                     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    usuario_id             BIGINT NOT NULL REFERENCES usuarios (id),
    nome                   TEXT NOT NULL CHECK (btrim(nome) <> ''),
    tipo                   TEXT NOT NULL CHECK (tipo IN ('corrente', 'poupanca', 'carteira', 'investimento')),
    saldo_inicial_centavos BIGINT NOT NULL DEFAULT 0,
    arquivada_em           TIMESTAMPTZ,
    criado_em              TIMESTAMPTZ NOT NULL DEFAULT now(),
    atualizado_em          TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Alvo das chaves estrangeiras compostas de transacoes.
    UNIQUE (id, usuario_id)
);

-- O nome de uma conta arquivada pode ser reutilizado.
CREATE UNIQUE INDEX contas_nome_unico ON contas (usuario_id, lower(nome)) WHERE arquivada_em IS NULL;

CREATE TABLE categorias (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    usuario_id    BIGINT NOT NULL REFERENCES usuarios (id),
    nome          TEXT NOT NULL CHECK (btrim(nome) <> ''),
    tipo          TEXT NOT NULL CHECK (tipo IN ('receita', 'despesa')),
    criado_em     TIMESTAMPTZ NOT NULL DEFAULT now(),
    atualizado_em TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Alvo das chaves estrangeiras compostas de transacoes.
    UNIQUE (id, usuario_id, tipo)
);

CREATE UNIQUE INDEX categorias_nome_unico ON categorias (usuario_id, tipo, lower(nome));

CREATE TABLE transacoes (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    usuario_id       BIGINT NOT NULL REFERENCES usuarios (id),
    conta_id         BIGINT NOT NULL,
    conta_destino_id BIGINT,
    categoria_id     BIGINT,
    tipo             TEXT NOT NULL CHECK (tipo IN ('receita', 'despesa', 'transferencia', 'rendimento')),
    valor_centavos   BIGINT NOT NULL,
    descricao        TEXT NOT NULL DEFAULT '',
    data             DATE NOT NULL,
    criado_em        TIMESTAMPTZ NOT NULL DEFAULT now(),
    atualizado_em    TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- As chaves incluem usuario_id para impedir o uso de contas e categorias de
    -- outra pessoa. A da categoria inclui também o tipo: uma despesa não aceita
    -- categoria de receita, e transferências e rendimentos não têm categoria.
    CONSTRAINT transacoes_conta_fk FOREIGN KEY (conta_id, usuario_id)
        REFERENCES contas (id, usuario_id),
    CONSTRAINT transacoes_conta_destino_fk FOREIGN KEY (conta_destino_id, usuario_id)
        REFERENCES contas (id, usuario_id),
    CONSTRAINT transacoes_categoria_fk FOREIGN KEY (categoria_id, usuario_id, tipo)
        REFERENCES categorias (id, usuario_id, tipo),

    -- O tipo define se o dinheiro entra ou sai. Só o rendimento pode ser
    -- negativo, pois um investimento também pode perder valor.
    CONSTRAINT transacoes_valor_valido
        CHECK (valor_centavos > 0 OR (tipo = 'rendimento' AND valor_centavos <> 0)),
    CONSTRAINT transacoes_destino_so_em_transferencia
        CHECK ((tipo = 'transferencia') = (conta_destino_id IS NOT NULL)),
    CONSTRAINT transacoes_contas_diferentes
        CHECK (conta_destino_id <> conta_id)
);

CREATE INDEX transacoes_usuario_data_idx ON transacoes (usuario_id, data DESC, id DESC);
CREATE INDEX transacoes_conta_idx ON transacoes (conta_id);
CREATE INDEX transacoes_conta_destino_idx ON transacoes (conta_destino_id);
CREATE INDEX transacoes_categoria_idx ON transacoes (categoria_id);

CREATE TRIGGER usuarios_atualizado_em BEFORE UPDATE ON usuarios
    FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER contas_atualizado_em BEFORE UPDATE ON contas
    FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER categorias_atualizado_em BEFORE UPDATE ON categorias
    FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER transacoes_atualizado_em BEFORE UPDATE ON transacoes
    FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

-- +goose Down
DROP TABLE transacoes;
DROP TABLE categorias;
DROP TABLE contas;
DROP TABLE usuarios;
DROP FUNCTION definir_atualizado_em();
