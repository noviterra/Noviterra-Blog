-- +goose Up
CREATE TABLE site_subscriptions (
  email VARCHAR(254) NOT NULL,
  created_at DATETIME(3) NOT NULL,
  PRIMARY KEY (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE site_feedback (
  id BIGINT NOT NULL AUTO_INCREMENT,
  author_id VARCHAR(36) NOT NULL,
  rating TINYINT NOT NULL,
  comment VARCHAR(280) NOT NULL,
  status TINYINT NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  deleted_at DATETIME(3) NULL,
  PRIMARY KEY (id),
  INDEX idx_feedback_status_id (status, id),
  INDEX idx_site_feedback_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE site_feedback;
DROP TABLE site_subscriptions;
