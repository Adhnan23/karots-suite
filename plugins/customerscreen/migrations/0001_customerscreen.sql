-- +goose Up
-- The customer screen's look: one row. The design is the system user's (Appearance); the rest the admin's.
CREATE TABLE cs_settings (
    id                SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    design            TEXT NOT NULL DEFAULT 'split' CHECK (design IN ('poster', 'split', 'clock', 'tiles')),
    colours           JSONB NOT NULL DEFAULT '{}',
    idle_big          TEXT NOT NULL DEFAULT '',
    idle_small        TEXT NOT NULL DEFAULT '',
    paid_big          TEXT NOT NULL DEFAULT 'Thank you!',
    paid_small        TEXT NOT NULL DEFAULT '',
    ticker            TEXT[] NOT NULL DEFAULT '{}',
    ads_while_selling BOOLEAN NOT NULL DEFAULT true,
    paid_seconds      INT NOT NULL DEFAULT 6 CHECK (paid_seconds BETWEEN 2 AND 30),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO cs_settings DEFAULT VALUES;

-- The slideshow: each file lives in uploads/customerscreen/ (never in the database, never backed up).
CREATE TABLE cs_media (
    id         BIGSERIAL PRIMARY KEY,
    kind       TEXT NOT NULL CHECK (kind IN ('picture', 'video')),
    url        TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL DEFAULT '',
    size       BIGINT NOT NULL CHECK (size > 0),
    seconds    INT NOT NULL DEFAULT 8 CHECK (seconds BETWEEN 2 AND 120),
    position   INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- A screen (second monitor, later a tablet): its key (stored hashed), its pairing code while it follows no
-- till, and the till device it follows.
CREATE TABLE cs_screens (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT NOT NULL DEFAULT '',
    key_hash   TEXT NOT NULL UNIQUE,
    code       TEXT,
    code_until TIMESTAMPTZ,
    device     TEXT,
    linked_at  TIMESTAMPTZ,
    last_seen  TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE cs_screens;
DROP TABLE cs_media;
DROP TABLE cs_settings;
