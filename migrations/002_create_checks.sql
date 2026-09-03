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