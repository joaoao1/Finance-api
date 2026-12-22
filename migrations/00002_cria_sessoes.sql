-- +goose Up
CREATE TABLE sessoes (
    -- Guarda só o hash: quem ler o banco não consegue usar as sessões.
    token_hash BYTEA PRIMARY KEY,
    usuario_id BIGINT NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    expira_em  TIMESTAMPTZ NOT NULL,
    criado_em  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX sessoes_usuario_idx ON sessoes (usuario_id);
CREATE INDEX sessoes_expira_em_idx ON sessoes (expira_em);

-- +goose Down
DROP TABLE sessoes;
