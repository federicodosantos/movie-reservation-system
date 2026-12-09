-- activate btree_gist extension
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- create the enum type first
CREATE TYPE role AS ENUM ('ADMIN', 'USER');

CREATE TABLE IF NOT EXISTS roles (
    id INT PRIMARY KEY,
    name role NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
