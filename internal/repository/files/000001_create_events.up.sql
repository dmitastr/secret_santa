CREATE TABLE IF NOT EXISTS events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    owner_id INTERGER,
    title TEXT NOT NULL,
    description TEXT,
    slug TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'collecting', 'distributed', 'completed', 'cancelled')),

    is_closed BOOLEAN NOT NULL,
    created_at    DATETIME
);

CREATE INDEX IF NOT EXISTS idx_events_creator_id ON events (owner_id);
CREATE INDEX IF NOT EXISTS idx_events_status ON events (status);

