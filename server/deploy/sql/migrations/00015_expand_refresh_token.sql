-- +goose Up
ALTER TABLE auth MODIFY COLUMN refresh_token VARCHAR(512) NOT NULL;

-- +goose Down
-- Run only after clearing/revoking tokens whose length is greater than 256.
ALTER TABLE auth MODIFY COLUMN refresh_token VARCHAR(256) NOT NULL;
