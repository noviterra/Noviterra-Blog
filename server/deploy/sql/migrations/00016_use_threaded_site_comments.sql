-- +goose Up
ALTER TABLE site_feedback
  DROP COLUMN rating,
  ADD COLUMN parent_id BIGINT NOT NULL DEFAULT 0,
  ADD COLUMN root_id BIGINT NOT NULL DEFAULT 0;

-- 已有文字评论作为首评保留，每条记录使用自身 ID 作为根节点。
UPDATE site_feedback SET root_id = id;

ALTER TABLE site_feedback
  ADD INDEX idx_feedback_parent (parent_id),
  ADD INDEX idx_feedback_root_status_id (root_id, status, id);

-- +goose Down
-- 评分历史已移除，回滚使用 0 表示无评分记录。
ALTER TABLE site_feedback
  DROP INDEX idx_feedback_parent,
  DROP INDEX idx_feedback_root_status_id,
  DROP COLUMN parent_id,
  DROP COLUMN root_id,
  ADD COLUMN rating TINYINT NOT NULL DEFAULT 0;
