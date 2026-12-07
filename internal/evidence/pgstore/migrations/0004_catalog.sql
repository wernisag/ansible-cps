CREATE TABLE catalog_records (
    kind         text NOT NULL,
    id           text NOT NULL,
    version      bigint NOT NULL,
    content      jsonb NOT NULL,
    content_hash text NOT NULL,
    deleted      boolean NOT NULL DEFAULT false,
    PRIMARY KEY (kind, id)
);
