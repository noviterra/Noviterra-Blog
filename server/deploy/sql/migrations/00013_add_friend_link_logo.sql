-- +goose Up
ALTER TABLE friend_links ADD COLUMN link_logo VARCHAR(255) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE friend_links DROP COLUMN link_logo;
