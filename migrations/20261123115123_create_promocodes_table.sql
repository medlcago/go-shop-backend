-- +goose Up
-- +goose StatementBegin
CREATE TYPE discount_type AS ENUM ('percentage', 'fixed');

CREATE TABLE promocodes
(
    id               UUID PRIMARY KEY       DEFAULT gen_random_uuid(),
    code             VARCHAR(64)   NOT NULL,
    discount_type    discount_type NOT NULL,
    discount_value   BIGINT        NOT NULL CHECK ( discount_value > 0 ),
    max_discount     BIGINT CHECK ( max_discount > 0 ),
    min_order_amount BIGINT        NOT NULL DEFAULT 0 CHECK ( min_order_amount >= 0 ),
    max_uses         INTEGER       NOT NULL DEFAULT 0 CHECK ( max_uses >= 0 ),
    used_count       INTEGER       NOT NULL DEFAULT 0 CHECK ( used_count >= 0 ),
    is_active        BOOLEAN       NOT NULL DEFAULT TRUE,
    expires_at       TIMESTAMPTZ,
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_promocodes_code_unique ON promocodes (code);

CREATE INDEX idx_promocodes_deleted_at ON promocodes (deleted_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS promocodes;
DROP TYPE IF EXISTS discount_type;
-- +goose StatementEnd
