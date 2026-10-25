-- Everpair initial schema.
-- Every user always belongs to a couple space (a solo space until a partner joins),
-- so all content is scoped by couple_id and visibility is enforced per query.

CREATE TABLE couples (
    id          text PRIMARY KEY,
    invite_code text NOT NULL UNIQUE,
    anniversary date,
    theme       text NOT NULL DEFAULT 'rose',
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id            text PRIMARY KEY,
    email         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    name          text NOT NULL,
    avatar        text NOT NULL DEFAULT '',
    birthday      date,
    couple_id     text NOT NULL REFERENCES couples(id),
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX users_couple_idx ON users(couple_id);

CREATE TABLE sessions (
    token_hash text PRIMARY KEY,
    user_id    text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_user_idx ON sessions(user_id);

CREATE TABLE uploads (
    id         text PRIMARY KEY,
    couple_id  text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    owner_id   text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mime       text NOT NULL,
    size       integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Interests: owner wrote it, subject is whose interest it is.
-- owner = subject: my own wishlist (shared or private).
-- owner != subject: a secret clue I noted about my partner (always private).
CREATE TABLE interests (
    id         text PRIMARY KEY,
    couple_id  text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    owner_id   text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    subject_id text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category   text NOT NULL,
    title      text NOT NULL,
    note       text NOT NULL DEFAULT '',
    image_id   text NOT NULL DEFAULT '',
    link       text NOT NULL DEFAULT '',
    priority   smallint NOT NULL DEFAULT 2,
    price      bigint NOT NULL DEFAULT 0,
    visibility text NOT NULL DEFAULT 'shared',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX interests_couple_subject_idx ON interests(couple_id, subject_id);

-- Private per-user "I already gifted this" mark, so the recipient never sees it.
CREATE TABLE interest_gifts (
    interest_id text NOT NULL REFERENCES interests(id) ON DELETE CASCADE,
    user_id     text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    gifted_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (interest_id, user_id)
);

CREATE TABLE occasions (
    id         text PRIMARY KEY,
    couple_id  text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    created_by text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      text NOT NULL,
    kind       text NOT NULL DEFAULT 'custom',
    date       date NOT NULL,
    yearly     boolean NOT NULL DEFAULT true,
    secret     boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX occasions_couple_idx ON occasions(couple_id);

CREATE TABLE plans (
    id           text PRIMARY KEY,
    couple_id    text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    created_by   text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title        text NOT NULL,
    idea_id      text NOT NULL DEFAULT '',
    kind         text NOT NULL DEFAULT '',
    scheduled_on date,
    budget       smallint NOT NULL DEFAULT 1,
    setting      text NOT NULL DEFAULT 'out',
    notes        text NOT NULL DEFAULT '',
    secret       boolean NOT NULL DEFAULT false,
    status       text NOT NULL DEFAULT 'planned',
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX plans_couple_idx ON plans(couple_id, status);

CREATE TABLE memories (
    id          text PRIMARY KEY,
    couple_id   text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    created_by  text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       text NOT NULL,
    happened_on date NOT NULL,
    place       text NOT NULL DEFAULT '',
    cost        bigint NOT NULL DEFAULT 0,
    kind        text NOT NULL DEFAULT '',
    idea_id     text NOT NULL DEFAULT '',
    story       text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX memories_couple_idx ON memories(couple_id, happened_on DESC);

CREATE TABLE memory_photos (
    memory_id text NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
    upload_id text NOT NULL REFERENCES uploads(id) ON DELETE CASCADE,
    position  integer NOT NULL DEFAULT 0,
    PRIMARY KEY (memory_id, upload_id)
);

-- Each partner reacts independently. again: 1 = do it again, 0 = maybe, -1 = not again.
CREATE TABLE memory_reactions (
    memory_id  text NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
    user_id    text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rating     smallint NOT NULL,
    again      smallint NOT NULL DEFAULT 0,
    note       text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (memory_id, user_id)
);

CREATE TABLE idea_feedback (
    couple_id  text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    user_id    text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    idea_id    text NOT NULL,
    action     text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, idea_id)
);
CREATE INDEX idea_feedback_couple_idx ON idea_feedback(couple_id);

CREATE TABLE question_log (
    couple_id   text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    question_id text NOT NULL,
    status      text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (couple_id, question_id)
);

CREATE TABLE guess_rounds (
    id          text PRIMARY KEY,
    couple_id   text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    question_id text NOT NULL,
    answerer_id text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    guesser_id  text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    answer      smallint NOT NULL,
    guess       smallint,
    created_at  timestamptz NOT NULL DEFAULT now(),
    guessed_at  timestamptz
);
CREATE INDEX guess_rounds_couple_idx ON guess_rounds(couple_id, created_at DESC);

CREATE TABLE rewards (
    id         text PRIMARY KEY,
    couple_id  text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    created_by text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
