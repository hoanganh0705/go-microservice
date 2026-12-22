-- +goose Up
CREATE TABLE members (
    id                  uuid PRIMARY KEY DEFAULT uuidv7(),
    tenant_id           uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    role                text NOT NULL,
    email               text NOT NULL,
    created_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE(tenant_id, email)
);

-- +goose Down
DROP TABLE members;