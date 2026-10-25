-- Daily mood check-ins. One row per user per day; partners see a row only when shared.
CREATE TABLE moods (
    user_id    text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    couple_id  text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    day        date NOT NULL,
    mood       smallint NOT NULL,
    energy     smallint NOT NULL DEFAULT 2,
    stress     smallint NOT NULL DEFAULT 0,
    tags       text[] NOT NULL DEFAULT '{}',
    note       text NOT NULL DEFAULT '',
    shared     boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, day)
);
CREATE INDEX moods_couple_day_idx ON moods(couple_id, day DESC);

-- What the assistant showed and how the user responded, so it can avoid repeating itself.
CREATE TABLE assistant_log (
    user_id    text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item_key   text NOT NULL,
    action     text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, item_key, action)
);
