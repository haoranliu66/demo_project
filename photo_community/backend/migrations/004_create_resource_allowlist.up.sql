CREATE TABLE IF NOT EXISTS resource_allowlist (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    resource_id BIGINT UNSIGNED NOT NULL,
    subject_type VARCHAR(16) NOT NULL,
    subject_id BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_resource_allowlist_subject (resource_id, subject_type, subject_id),
    KEY idx_resource_allowlist_subject (subject_type, subject_id),
    CONSTRAINT fk_resource_allowlist_resource FOREIGN KEY (resource_id) REFERENCES posts_resource (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
