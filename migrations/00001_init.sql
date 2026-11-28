-- +goose Up
-- Skeleton schema: only what work item 1 uses. Item 2 replaces it in place.
CREATE TABLE users (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name text NOT NULL,
    email      text NOT NULL,
    phone      text NOT NULL
);

CREATE TABLE campaigns (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    brief      text NOT NULL,
    status     text NOT NULL DEFAULT 'draft',
    content    jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE messages (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    campaign_id bigint NOT NULL REFERENCES campaigns (id),
    user_id     bigint NOT NULL REFERENCES users (id),
    channel     text NOT NULL,
    status      text NOT NULL DEFAULT 'pending',
    UNIQUE (campaign_id, user_id, channel)
);
