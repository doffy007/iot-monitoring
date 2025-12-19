CREATE TABLE IF NOT EXISTS job_logs (
    id BIGINT PRIMARY KEY,
    job_id VARCHAR(100),
    job_type VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL,
    message TEXT,
    duration_ms INTEGER,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);