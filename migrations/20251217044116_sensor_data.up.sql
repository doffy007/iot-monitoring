CREATE TABLE IF NOT EXISTS sensor_data (
    id BIGINT PRIMARY KEY,
    sensor_id BIGINT NOT NULL REFERENCES sensors(id) ON DELETE CASCADE,
    value DECIMAL(10, 2) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    client_url VARCHAR(500) NOT NULL,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);