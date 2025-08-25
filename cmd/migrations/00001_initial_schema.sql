-- +goose Up
-- +goose StatementBegin
CREATE TABLE person (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    email VARCHAR(100),
    phone VARCHAR(20),
    about TEXT
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE person;

-- +goose StatementEnd