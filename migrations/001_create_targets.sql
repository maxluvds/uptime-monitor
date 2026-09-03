CREATE TABLE IF NOT EXISTS targets (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    interval INT NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    last_check_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);