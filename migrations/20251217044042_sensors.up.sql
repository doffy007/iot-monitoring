CREATE TABLE sensors (
    id BIGINT PRIMARY KEY,
    sensor_id UUID UNIQUE NOT NULL,
    device_id BIGINT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(100),
    unit VARCHAR(50),
    status VARCHAR(50) DEFAULT 'active',
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);