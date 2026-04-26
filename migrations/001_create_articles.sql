-- migrations/001_create_articles.sql

CREATE TABLE articles (
    id                  BIGSERIAL    PRIMARY KEY,
    source              VARCHAR(100) NOT NULL,
    url                 TEXT         NOT NULL,
    url_hash            CHAR(64)     NOT NULL,       -- SHA-256 of normalized URL
    title               TEXT         NOT NULL,
    author              TEXT,
    published_at        TIMESTAMPTZ,
    scraped_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    content_status      VARCHAR(20)  NOT NULL DEFAULT 'pending',
    -- values: 'pending', 'processing', 'done', 'failed'
    content_fetched_at  TIMESTAMPTZ,                 -- filled by fetcher on completion
    metadata            JSONB                        -- plugin-specific extras
);

CREATE UNIQUE INDEX idx_articles_url_hash      ON articles(url_hash);
CREATE INDEX        idx_articles_source        ON articles(source);
CREATE INDEX        idx_articles_published_at  ON articles(published_at DESC);

-- partial index for the fetcher queue — only indexes rows that need work
CREATE INDEX        idx_articles_content_queue ON articles(scraped_at ASC)
    WHERE content_status = 'pending';
