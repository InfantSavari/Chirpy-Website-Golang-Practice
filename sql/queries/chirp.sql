-- name: InsertChip :one
INSERT INTO chirp(id, created_at, updated_at, body, user_id, is_chirpy_red)
VALUES(
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2,
    false
) RETURNING *;

-- name: GetChirps :one
SELECT * FROM chirp where id = $1;

-- name: DeleteChripsByID :exec
DELETE FROM chirp
WHERE id = $1;
