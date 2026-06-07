-- +goose Up
CREATE TABLE userData(
	id UUID PRIMARY KEY,
	created_at TIMESTAMP NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
	hashed_password TEXT NOT NULL DEFAULT 'unset',
	email TEXT NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE user;
