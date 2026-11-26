-- +goose Up
ALTER TABLE charging_redemptions
    ADD COLUMN settled_order_id text,
    ADD CONSTRAINT charging_redemptions_settled_order_fk
        FOREIGN KEY (lot_id, settled_order_id) REFERENCES settled_charging_orders (lot_id, source_order_id),
    ADD CONSTRAINT charging_redemptions_settled_order_matches_source
        CHECK (settled_order_id IS NULL OR settled_order_id = source_order_id);

-- +goose Down
ALTER TABLE charging_redemptions
    DROP CONSTRAINT charging_redemptions_settled_order_matches_source,
    DROP CONSTRAINT charging_redemptions_settled_order_fk,
    DROP COLUMN settled_order_id;
