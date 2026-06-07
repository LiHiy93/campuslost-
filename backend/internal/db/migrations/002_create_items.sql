CREATE TABLE items (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id),
    type         VARCHAR(10) NOT NULL CHECK (type IN ('lost', 'found')),
    category     VARCHAR(100) NOT NULL,
    title        VARCHAR(255) NOT NULL,
    description  TEXT NOT NULL,
    location     VARCHAR(255) NOT NULL,
    event_time   TIMESTAMPTZ NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'claimed', 'returned', 'expired')),
    photo_file_id VARCHAR(255),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX items_user_id_idx    ON items(user_id);
CREATE INDEX items_type_status_idx ON items(type, status);
