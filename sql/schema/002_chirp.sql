-- +goose Up
CREATE TABLE chirp(
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    body TEXT NOT NULL,
    user_id UUID NOT NULL,
    FOREIGN KEY(user_id) REFERENCES userData(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE chirp;