-- +goose Up
ALTER TABLE article
  ADD COLUMN category VARCHAR(100) NOT NULL DEFAULT '',
  ADD COLUMN status TINYINT NOT NULL DEFAULT 1,
  ADD INDEX idx_article_visibility_category (is_deleted, status, category);

-- +goose Down
ALTER TABLE article
  DROP INDEX idx_article_visibility_category,
  DROP COLUMN status,
  DROP COLUMN category;
