-- +goose Up
-- The whole data model. It was edited in place until submission. A change after that is a new file:
-- goose does not run this one again on a database that has it.
-- Constraints carry every invariant the database can express, so no code path can forget one.

CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name    text NOT NULL,
    email         text NOT NULL UNIQUE,
    phone         text NOT NULL UNIQUE,
    city          text NOT NULL,
    sms_consent   boolean NOT NULL,
    email_consent boolean NOT NULL
);

CREATE TABLE events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES users (id),
    type        text NOT NULL CHECK (type IN ('product_view', 'add_to_cart', 'purchase')),
    occurred_at timestamptz NOT NULL
);
-- Serves the rule compiler's EXISTS (user, type, within N days).
CREATE INDEX events_user_type_time ON events (user_id, type, occurred_at);

CREATE TABLE campaigns (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    brief           text NOT NULL,
    status          text NOT NULL DEFAULT 'draft'
                    CHECK (status IN ('draft', 'audience_ready', 'content_ready', 'sending', 'completed', 'cancelled')),
    rule            jsonb,
    content         jsonb, -- one variant: sms, email_subject, email_body
    lengths         jsonb, -- the limited texts' lengths with the longest first name, measured when the content was saved
    content_version integer NOT NULL DEFAULT 0, -- goes up on every save and never down
    -- The generation lease: while this is in the future, one content generation is running. Database clock.
    generating_until timestamptz,
    approved_at     timestamptz, -- when sending started; database clock
    completed_at    timestamptz, -- when the worker found no open message left; database clock
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    -- Past draft a campaign has an audience, and past audience_ready it has content. Cancelled keeps whatever it had.
    CHECK (status IN ('draft', 'cancelled') OR rule IS NOT NULL),
    CHECK (status IN ('draft', 'audience_ready', 'cancelled') OR content IS NOT NULL),
    CHECK ((content IS NULL) = (lengths IS NULL)),
    -- A campaign that is sending or completed was approved, and no other was.
    CHECK ((approved_at IS NOT NULL) = (status IN ('sending', 'completed'))),
    -- One direction only: the worker sets completed_at with the status, and the locked test of
    -- approval after completion sets the status alone.
    CHECK (completed_at IS NULL OR status = 'completed')
);

-- The send queue: one row per (campaign, user, channel) is both the job and its delivery status.
CREATE TABLE messages (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    campaign_id     bigint NOT NULL REFERENCES campaigns (id),
    user_id         bigint NOT NULL REFERENCES users (id),
    channel         text NOT NULL CHECK (channel IN ('sms', 'email')),
    status          text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'sending', 'retry', 'sent', 'failed', 'skipped')),
    attempts        integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt_at timestamptz NOT NULL DEFAULT now(), -- database clock, never the worker's
    locked_at       timestamptz,
    last_error      text,
    sent_at         timestamptz,
    UNIQUE (campaign_id, user_id, channel),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL))
);
-- The worker claims from here: only rows still waiting, oldest due first.
CREATE INDEX messages_claimable ON messages (channel, next_attempt_at) WHERE status IN ('pending', 'retry');
-- The reaper looks for stale claims every second: only the rows an attempt has now.
CREATE INDEX messages_sending ON messages (locked_at) WHERE status = 'sending';
-- The dashboard counts by (campaign, channel, status).
CREATE INDEX messages_dashboard ON messages (campaign_id, channel, status);
