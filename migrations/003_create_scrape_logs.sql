-- migrations/003_create_scrape_logs.sql

CREATE TABLE scrape_logs (
    id             BIGSERIAL    PRIMARY KEY,
    source         VARCHAR(100) NOT NULL,
    started_at     TIMESTAMPTZ  NOT NULL,
    finished_at    TIMESTAMPTZ,
    status         VARCHAR(20)  NOT NULL,    -- 'success', 'partial', 'failed', 'circuit_open'
    articles_found INT          DEFAULT 0,
    articles_new   INT          DEFAULT 0,
    error_msg      TEXT
);

CREATE INDEX idx_scrape_logs_source ON scrape_logs(source, started_at DESC);
