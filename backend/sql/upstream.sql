CREATE TABLE IF NOT EXISTS upstreams (
    id TEXT PRIMARY KEY DEFAULT gen_random_uuid()::TEXT,
    name TEXT NOT NULL UNIQUE,
    destinations JSONB NOT NULL DEFAULT '[]'::jsonb,
    routes JSONB NOT NULL DEFAULT '[]'::jsonb,
    load_balancing JSONB NOT NULL DEFAULT '{"algorithm":"round_robin"}'::jsonb
);