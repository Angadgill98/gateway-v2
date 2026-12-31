CREATE TABLE IF NOT EXISTS destinations (
    id TEXT PRIMARY KEY DEFAULT gen_random_uuid()::TEXT,
    upstream_id TEXT NOT NULL REFERENCES upstreams(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    weight INTEGER NOT NULL DEFAULT 1,
    healthy BOOLEAN NOT NULL DEFAULT TRUE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    health_check_route TEXT NOT NULL DEFAULT '/',
    health_check_interval INTEGER NOT NULL DEFAULT 30
);