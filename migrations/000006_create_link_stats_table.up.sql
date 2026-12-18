CREATE TABLE link_stats(
    id SERIAL PRIMARY KEY,
    link_id INTEGER NOT NULL REFERENCES links(id) ON DELETE CASCADE,
    stat_date DATE NOT NULL,
    clicks INTEGER DEFAULT 0 NOT NULL,
    UNIQUE(link_id, stat_date)
);