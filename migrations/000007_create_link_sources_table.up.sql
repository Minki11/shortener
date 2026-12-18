CREATE TABLE link_sources(
    id SERIAL PRIMARY KEY,
    link_id INTEGER NOT NULL REFERENCES links(id) ON DELETE CASCADE,
    source TEXT NOT NULL,
    clicks INTEGER NOT NULL DEFAULT 0,
    UNIQUE(source, link_id)
);