-- +goose Up
-- +goose StatementBegin
ALTER TABLE orders
    ADD COLUMN promocode VARCHAR(64);
ALTER TABLE orders
    ADD COLUMN discount BIGINT NOT NULL DEFAULT 0 CHECK (discount >= 0);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE orders
    DROP COLUMN promocode;
ALTER TABLE orders
    DROP COLUMN discount;
-- +goose StatementEnd
