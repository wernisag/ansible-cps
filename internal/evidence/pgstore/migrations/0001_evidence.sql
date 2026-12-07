CREATE TABLE evidence (
    event_id    text PRIMARY KEY,
    stream      text NOT NULL,
    seq         bigint NOT NULL,
    at          timestamptz NOT NULL,
    type        text NOT NULL,
    actor       jsonb NOT NULL,
    data        jsonb NOT NULL,
    basis       jsonb,
    checked     jsonb,
    not_checked jsonb,
    prev_hash   text NOT NULL,
    hash        text NOT NULL,
    UNIQUE (stream, seq)
);

CREATE INDEX evidence_stream_seq ON evidence (stream, seq);

CREATE FUNCTION evidence_no_mutate() RETURNS trigger AS
$$
BEGIN
    RAISE EXCEPTION 'evidence is append-only';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER evidence_append_only
    BEFORE UPDATE OR DELETE OR TRUNCATE ON evidence
    FOR EACH STATEMENT EXECUTE FUNCTION evidence_no_mutate();
