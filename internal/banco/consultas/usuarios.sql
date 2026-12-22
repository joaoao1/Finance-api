-- name: CriarUsuario :one
INSERT INTO usuarios (nome, email, senha_hash)
VALUES (@nome, @email, @senha_hash)
RETURNING *;

-- name: BuscarUsuarioPorEmail :one
SELECT * FROM usuarios WHERE lower(email) = lower(@email);
