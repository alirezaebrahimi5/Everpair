-- Shared growth goals ("let's grow together"). Both partners check in independently.
-- Progress is measured per day or week against a target; there are no streaks to break.
CREATE TABLE goals (
    id         text PRIMARY KEY,
    couple_id  text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    created_by text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      text NOT NULL,
    icon       text NOT NULL DEFAULT 'plant',
    cadence    text NOT NULL DEFAULT 'weekly',
    target     smallint NOT NULL DEFAULT 1,
    archived   boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX goals_couple_idx ON goals(couple_id, archived);

CREATE TABLE goal_checkins (
    id         text PRIMARY KEY,
    goal_id    text NOT NULL REFERENCES goals(id) ON DELETE CASCADE,
    user_id    text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day        date NOT NULL,
    note       text NOT NULL DEFAULT '',
    rating     smallint NOT NULL DEFAULT 0,
    photo_id   text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (goal_id, user_id, day)
);
CREATE INDEX goal_checkins_goal_idx ON goal_checkins(goal_id, day DESC);
