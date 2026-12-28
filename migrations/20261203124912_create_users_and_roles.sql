-- +goose Up
CREATE TABLE roles (
    name TEXT PRIMARY KEY,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT roles_names_chk CHECK(name IN ('learner', 'administrator'))
);

INSERT INTO roles (name, description) VALUES
    ('learner', 'Default role for every new user'),
    ('administrator', 'Problem and test administration');

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    auth_subject TEXT NOT NULL,
    email TEXT,
    display_name TEXT,
    role TEXT NOT NULL DEFAULT 'learner' REFERENCES roles(name),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_auth_subject_key UNIQUE(auth_subject),
    CONSTRAINT users_auth_subject_len CHECK(char_length(auth_subject) BETWEEN 1 AND 255),
    CONSTRAINT users_email_len CHECK(email IS NULL OR char_length(email) BETWEEN 1 AND 320),
    CONSTRAINT users_display_name_len CHECK(display_name IS NULL OR char_length(display_name) BETWEEN 1 AND 100)
);

-- +goose Down
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS roles;