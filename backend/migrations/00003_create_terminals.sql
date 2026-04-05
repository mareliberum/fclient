-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS terminals (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    serial_number TEXT    NOT NULL UNIQUE,
    address       TEXT    NOT NULL DEFAULT '',
    name          TEXT    NOT NULL,
    description   TEXT    NOT NULL DEFAULT '',
    is_active     INTEGER NOT NULL DEFAULT 1,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS terminals;
-- +goose StatementEnd
