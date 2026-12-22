-- name: CriarCategoria :one
INSERT INTO categorias (usuario_id, nome, tipo)
VALUES (@usuario_id, @nome, @tipo)
RETURNING *;

-- name: ListarCategorias :many
SELECT * FROM categorias
WHERE usuario_id = @usuario_id
ORDER BY tipo, nome, id;
