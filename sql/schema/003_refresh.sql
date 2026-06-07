-- +goose Up
CREATE TABLE refresh_tokens (
    token TEXT PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    user_id    UUID NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP,

    CONSTRAINT fk_refresh_token_user
    FOREIGN KEY(user_id)
    REFERENCES userData(id)
    ON DELETE CASCADE
);

-- +goose Down
DROP TABLE refresh_tokens;
