CREATE TABLE job_queue (
    job_id       text PRIMARY KEY,
    state        text NOT NULL,
    worker_id    text NOT NULL DEFAULT '',
    enqueued_at  timestamptz NOT NULL,
    heartbeat_at timestamptz
);

CREATE INDEX job_queue_claim ON job_queue (state, enqueued_at);
