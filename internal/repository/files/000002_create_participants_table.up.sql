CREATE TABLE IF NOT EXISTS participants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTERGER NOT NULL,
    event_id INTERGER NOT NULL,
    giver_id INTEGER,
    wish TEXT,
    joined_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_event_participants_user_id ON participants (user_id);