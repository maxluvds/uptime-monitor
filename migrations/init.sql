CREATE TABLE IF NOT EXISTS targets (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    interval INT NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    last_check_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS checks (
    id UUID PRIMARY KEY,
    target_id UUID REFERENCES targets(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    status_code INT,
    response_time BIGINT,
    error_msg TEXT,
    checked_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_checks_target_id ON checks(target_id);