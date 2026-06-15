ALTER TABLE posts_resource
    CHANGE COLUMN content description TEXT NULL,
    MODIFY COLUMN status VARCHAR(16) NOT NULL DEFAULT 'DRAFT',
    ADD COLUMN content_url VARCHAR(2048) NOT NULL DEFAULT '' AFTER description,
    ADD COLUMN thumbnail_url VARCHAR(2048) NOT NULL DEFAULT '' AFTER content_url,
    ADD COLUMN req_points BIGINT NOT NULL DEFAULT 0 AFTER thumbnail_url,
    ADD COLUMN req_group_id BIGINT UNSIGNED NOT NULL DEFAULT 0 AFTER req_points,
    ADD COLUMN geo_limit_code VARCHAR(64) NOT NULL DEFAULT '' AFTER req_group_id,
    ADD KEY idx_posts_resource_status_created (status, created_at);
