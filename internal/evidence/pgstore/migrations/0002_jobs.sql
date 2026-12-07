CREATE TABLE jobs (
    id     text PRIMARY KEY,
    status text NOT NULL,
    reason text NOT NULL DEFAULT ''
);

CREATE TABLE host_results (
    job_id       text NOT NULL,
    fqdn         text NOT NULL,
    status       text NOT NULL,
    reason       text NOT NULL DEFAULT '',
    verification text NOT NULL DEFAULT '',
    PRIMARY KEY (job_id, fqdn)
);
