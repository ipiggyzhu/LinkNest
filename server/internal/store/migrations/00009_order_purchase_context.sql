-- Keep the subscription state that determined an order's purchase kind. This
-- lets payment fulfillment detect a later plan switch without changing older
-- orders, which have no context row and require manual handling when ambiguous.
-- +goose Up
CREATE TABLE order_purchase_context (
    order_id        bigint PRIMARY KEY REFERENCES orders (id) ON DELETE CASCADE,
    source_plan_id  bigint,
    created_at      timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE order_purchase_context;
