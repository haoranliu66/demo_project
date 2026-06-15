ALTER TABLE user_groups
    DROP INDEX uk_user_groups_user_group,
    DROP INDEX idx_user_groups_group_key,
    CHANGE COLUMN group_key group_id BIGINT UNSIGNED NOT NULL,
    ADD UNIQUE KEY uk_user_groups_user_group (user_id, group_id),
    ADD KEY idx_user_groups_group_id (group_id);
