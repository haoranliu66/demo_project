ALTER TABLE points_ledger
    CHANGE COLUMN change_amount points_delta BIGINT NOT NULL,
    CHANGE COLUMN business_type action_type VARCHAR(64) NOT NULL,
    CHANGE COLUMN business_id idempotent_key VARCHAR(64) NOT NULL,
    ADD COLUMN related_resource_id BIGINT UNSIGNED NOT NULL DEFAULT 0 AFTER user_id,
    DROP INDEX idx_points_ledger_business,
    ADD UNIQUE KEY uk_idempotent (idempotent_key),
    ADD KEY idx_points_ledger_resource (related_resource_id);
