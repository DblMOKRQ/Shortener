CREATE TABLE IF NOT EXISTS links (
    id UUID PRIMARY KEY,
    url TEXT NOT NULL,
    alias TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS analytics (
    id UUID NOT NULL REFERENCES links(id) ON DELETE CASCADE,
    visited_at TIMESTAMPTZ NOT NULL,
    user_agent TEXT,
    ip_address INET
)