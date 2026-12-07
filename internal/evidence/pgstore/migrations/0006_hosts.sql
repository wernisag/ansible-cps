CREATE TABLE host_blocks (
    fqdn    text PRIMARY KEY,
    blocked boolean NOT NULL DEFAULT false,
    reason  text NOT NULL DEFAULT ''
);

CREATE TABLE host_keys (
    fqdn        text PRIMARY KEY,
    trusted     boolean NOT NULL DEFAULT false,
    fingerprint text NOT NULL DEFAULT '',
    by          text NOT NULL DEFAULT ''
);
