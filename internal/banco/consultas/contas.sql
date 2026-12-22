-- name: CriarConta :one
INSERT INTO contas (usuario_id, nome, tipo, saldo_inicial_centavos)
VALUES (@usuario_id, @nome, @tipo, @saldo_inicial_centavos)
RETURNING *;

-- name: ListarContasComSaldo :many
-- Calcula o saldo das contas ativas até a data informada, sem contar
-- lançamentos futuros.
SELECT
    sqlc.embed(contas),
    (contas.saldo_inicial_centavos + COALESCE((
        SELECT sum(CASE
            WHEN t.tipo = 'despesa' THEN -t.valor_centavos
            WHEN t.tipo = 'transferencia' AND t.conta_id = contas.id THEN -t.valor_centavos
            ELSE t.valor_centavos
        END)
        FROM transacoes t
        WHERE (t.conta_id = contas.id OR t.conta_destino_id = contas.id)
          AND t.data <= @ate
    ), 0))::BIGINT AS saldo_centavos
FROM contas
WHERE contas.usuario_id = @usuario_id AND contas.arquivada_em IS NULL
ORDER BY contas.nome, contas.id;
