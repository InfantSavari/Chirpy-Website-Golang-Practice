-- name: CreateUsers :one
INSERT INTO userData (id, created_at, updated_At, hashed_password, email)
VALUES(
	gen_random_uuid(),
	NOW(),
	NOW(),
	$1,
	$2
)
RETURNING *;


-- name: DeleteUsers :exec
DELETE FROM userData;

-- name: ReturnExistingUser :one
select * FROM userData WHERE email = $1;

-- name: ReturnId :one
SELECT * FROM userData WHERE id = $1;

-- name: UpdateEmail :exec
UPDATE userData
SET 
	email = $2,
	hashed_password = $3
WHERE id = $1;

-- name: UpdateRed :exec
UPDATE userData
SET
	is_chirpy_red = true
WHERE id = $1;