-- Gender is optional and only used to offer relevant features, like cycle tracking.
ALTER TABLE users ADD COLUMN gender text NOT NULL DEFAULT '';

-- Cycle tracking is opt-in and owned by the user. Partners only see the predicted phase and
-- dates when share is on; symptoms and notes stay private.
CREATE TABLE cycle_settings (
    user_id    text PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    enabled    boolean NOT NULL DEFAULT true,
    cycle_len  smallint NOT NULL DEFAULT 28,
    period_len smallint NOT NULL DEFAULT 5,
    pms_days   smallint NOT NULL DEFAULT 5,
    share      boolean NOT NULL DEFAULT false,
    comforts   text[] NOT NULL DEFAULT '{}',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE periods (
    id         text PRIMARY KEY,
    user_id    text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    start_day  date NOT NULL,
    end_day    date,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, start_day)
);
CREATE INDEX periods_user_idx ON periods(user_id, start_day DESC);

CREATE TABLE cycle_days (
    user_id  text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day      date NOT NULL,
    flow     smallint NOT NULL DEFAULT 0,
    symptoms text[] NOT NULL DEFAULT '{}',
    PRIMARY KEY (user_id, day)
);
