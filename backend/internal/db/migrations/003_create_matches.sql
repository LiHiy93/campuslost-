CREATE TABLE matches (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lost_item_id  UUID NOT NULL REFERENCES items(id),
    found_item_id UUID NOT NULL REFERENCES items(id),
    score        INT NOT NULL CHECK (score BETWEEN 0 AND 100),
    status       VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'rejected', 'expired')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX matches_lost_item_id_idx  ON matches(lost_item_id);
CREATE INDEX matches_found_item_id_idx ON matches(found_item_id);
