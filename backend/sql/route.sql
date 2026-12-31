CREATE TABLE IF NOT EXISTS routes (
    route_id TEXT PRIMARY KEY DEFAULT gen_random_uuid()::TEXT,
    upstream_id TEXT NOT NULL REFERENCES upstreams(id) ON DELETE CASCADE,
    route_name TEXT NOT NULL,
    path TEXT NOT NULL,
    methods JSONB NOT NULL DEFAULT '[]'::jsonb,
    opts JSONB NOT NULL DEFAULT '{}'::jsonb
);