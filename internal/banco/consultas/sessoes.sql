-- name: CriarSessao :exec
INSERT INTO sessoes (token_hash, usuario_id, expira_em)
VALUES (@token_hash, @usuario_id, @expira_em);

-- name: BuscarUsuarioPorSessao :one
SELECT usuarios.* FROM usuarios
JOIN sessoes ON sessoes.usuario_id = usuarios.id
WHERE sessoes.token_hash = @token_hash AND sessoes.expira_em > now();

-- name: ApagarSessao :exec
DELETE FROM sessoes WHERE token_hash = @token_hash;

-- name: ApagarSessoesExpiradas :exec
DELETE FROM sessoes WHERE expira_em <= now();
