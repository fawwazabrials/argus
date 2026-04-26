-- migrations/002_create_article_contents.sql

CREATE TABLE article_contents (
    id           BIGSERIAL PRIMARY KEY,
    article_id   BIGINT      NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    content      TEXT        NOT NULL,               -- cleaned plain text, no HTML
    fetched_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- AI stage columns — null until stage 3, populated in-place
    keywords     TEXT[],
    sentiment    VARCHAR(20),                        -- e.g. 'positive', 'negative', 'neutral'
    summary      TEXT,
    ai_metadata  JSONB,                              -- catch-all for any other AI outputs

    -- full-text search index across title (from articles) + content
    -- populated via trigger so it stays in sync automatically
    search_vector TSVECTOR
);

CREATE UNIQUE INDEX idx_article_contents_article_id ON article_contents(article_id);
CREATE INDEX        idx_article_contents_fetched_at ON article_contents(fetched_at DESC);
CREATE INDEX        idx_article_contents_fts        ON article_contents USING GIN(search_vector);

CREATE OR REPLACE FUNCTION update_search_vector() RETURNS trigger AS $$
BEGIN
    NEW.search_vector :=
        setweight(to_tsvector('indonesian', coalesce(
            (SELECT title FROM articles WHERE id = NEW.article_id), ''
        )), 'A') ||
        setweight(to_tsvector('indonesian', coalesce(NEW.content, '')), 'B');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_article_contents_search_vector
    BEFORE INSERT OR UPDATE ON article_contents
    FOR EACH ROW EXECUTE FUNCTION update_search_vector();
