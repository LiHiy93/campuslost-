CREATE TABLE claims (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    match_id    UUID NOT NULL REFERENCES matches(id),
    claimant_id UUID NOT NULL REFERENCES users(id),
    message     TEXT NOT NULL,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX claims_match_id_idx    ON claims(match_id);
CREATE INDEX claims_claimant_id_idx ON claims(claimant_id);
