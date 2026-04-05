-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS cards (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    card_number  TEXT    NOT NULL UNIQUE,
    balance      REAL    NOT NULL DEFAULT 0.0,
    is_blocked   INTEGER NOT NULL DEFAULT 0,
    owner_name   TEXT    NOT NULL DEFAULT '',
    phone_number TEXT    NOT NULL DEFAULT '',
    key_id       INTEGER NOT NULL REFERENCES keys(id),
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS cards;
-- +goose StatementEnd
