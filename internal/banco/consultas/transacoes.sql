-- name: CriarTransacao :one
INSERT INTO transacoes (
    usuario_id, conta_id, conta_destino_id, categoria_id, tipo, valor_centavos, descricao, data
) VALUES (
    @usuario_id, @conta_id, @conta_destino_id, @categoria_id, @tipo, @valor_centavos, @descricao, @data
)
RETURNING *;

-- name: ListarTransacoes :many
-- Lista as transações do período, incluindo as duas datas, da mais recente para
-- a mais antiga.
SELECT * FROM transacoes
WHERE usuario_id = @usuario_id AND data BETWEEN @inicio AND @fim
ORDER BY data DESC, id DESC
LIMIT @limite OFFSET @deslocamento;
