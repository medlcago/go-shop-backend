-- +goose Up
-- +goose StatementBegin
CREATE TABLE user_promocode_usages
(
    id           UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL REFERENCES users (id),
    promocode_id UUID        NOT NULL REFERENCES promocodes (id) ON DELETE RESTRICT,
    order_id     UUID        NOT NULL REFERENCES orders (id) ON DELETE RESTRICT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_user_promocode_usages_user_unique
    ON user_promocode_usages (user_id, promocode_id)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX idx_user_promocode_usages_order_unique
    ON user_promocode_usages (order_id)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_user_promocode_usages_deleted_at ON user_promocode_usages (deleted_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_promocode_usages;
-- +goose StatementEnd
