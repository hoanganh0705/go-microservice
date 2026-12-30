-- +goose Up
CREATE TABLE organizations (
<<<<<<< HEAD
    id         uuid PRIMARY KEY,
    name       text NOT NULL,
    slug       text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE organizations;
=======
    id              uuid        PRIMARY KEY,
    name            text        NOT NULL, 
    slug            text        NOT NULL UNIQUE, 
    created_at      timestamptz NOT NULL
);          

-- +goose Down
DROP TABLE organizations;
>>>>>>> origin/main
