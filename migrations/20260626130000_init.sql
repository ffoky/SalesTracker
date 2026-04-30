-- +goose Up
CREATE TABLE items (
    id          UUID             PRIMARY KEY,
    type        TEXT             NOT NULL,
    amount      DOUBLE PRECISION NOT NULL,
    category    TEXT             NOT NULL,
    occurred_at TIMESTAMPTZ      NOT NULL,
    note        TEXT             NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ      NOT NULL
);

CREATE INDEX idx_items_occurred_at ON items (occurred_at);
CREATE INDEX idx_items_category ON items (category);

-- +goose Down
DROP TABLE IF EXISTS items;
