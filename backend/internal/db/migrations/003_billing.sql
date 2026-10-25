-- Everpair Pro is a couple-wide subscription: whichever partner pays, both get Pro.
ALTER TABLE couples
    ADD COLUMN pro_until  timestamptz,
    ADD COLUMN pro_plan   text NOT NULL DEFAULT '',
    ADD COLUMN auto_renew boolean NOT NULL DEFAULT false;

CREATE TABLE payments (
    id         text PRIMARY KEY,
    couple_id  text NOT NULL REFERENCES couples(id) ON DELETE CASCADE,
    user_id    text REFERENCES users(id) ON DELETE SET NULL,
    plan       text NOT NULL,
    amount     bigint NOT NULL,
    status     text NOT NULL,
    provider   text NOT NULL,
    ref        text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX payments_couple_idx ON payments(couple_id, created_at DESC);
