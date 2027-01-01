-- +goose Up
CREATE TABLE users (
    id                 uuid PRIMARY KEY,
    name               text NOT NULL,
    email              text NOT NULL,
    email_confirmed_at timestamptz,
    password_hash      text NOT NULL,
    status             text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'deleting')),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz
);
CREATE UNIQUE INDEX users_email ON users (lower(email)) WHERE deleted_at IS NULL;

CREATE TABLE users_codes (
    id         uuid PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id),
    purpose    text NOT NULL CHECK (purpose IN ('confirm_email', 'reset_password')),
    code_hash  bytea NOT NULL,
    attempts   int NOT NULL DEFAULT 0,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE UNIQUE INDEX users_codes_open ON users_codes (user_id, purpose) WHERE used_at IS NULL AND deleted_at IS NULL;

CREATE TABLE todos (
    id          uuid PRIMARY KEY,
    owner_id    uuid NOT NULL,
    assignee_id uuid,
    given_by    uuid,
    due_at      timestamptz,
    delays      int NOT NULL DEFAULT 0,
    title       text NOT NULL,
    status      text NOT NULL CHECK (status IN ('processing', 'active', 'refused')),
    charge_id   uuid NOT NULL UNIQUE,
    done_at     timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    deleted_at  timestamptz
);
CREATE INDEX todos_owner_id ON todos (owner_id, created_at, id) WHERE deleted_at IS NULL;
CREATE INDEX todos_assignee_id ON todos (assignee_id, created_at, id) WHERE deleted_at IS NULL;
CREATE INDEX todos_processing ON todos (id) WHERE status = 'processing' AND deleted_at IS NULL;

CREATE TABLE billing_charges (
    id           uuid PRIMARY KEY,
    user_id      uuid NOT NULL,
    amount_cents int NOT NULL,
    status       text NOT NULL CHECK (status IN ('paid', 'declined')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    deleted_at   timestamptz
);

-- +goose Down
DROP TABLE billing_charges, todos, users_codes, users;
