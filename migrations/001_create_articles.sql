-- migrations/001_create_articles.sql

CREATE TABLE articles (
    id                  UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    source              VARCHAR(100) NOT NULL,
    url                 TEXT         NOT NULL,
    url_hash            CHAR(64)     NOT NULL UNIQUE,              -- SHA-256 of normalized URL
    title               TEXT         NOT NULL,
    author              TEXT,
    published_at        TIMESTAMPTZ,
    scraped_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    content_status      VARCHAR(20)  NOT NULL DEFAULT 'pending',  -- values: 'pending', 'processing', 'done', 'failed'
    content_fetched_at  TIMESTAMPTZ,                              -- filled by fetcher on completion
    metadata            JSONB                                     -- plugin-specific extras
);
