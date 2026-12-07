CREATE TABLE rbac_bindings (
    id      text PRIMARY KEY,
    role    text NOT NULL,
    subject jsonb NOT NULL,
    scope   jsonb NOT NULL,
    version bigint NOT NULL,
    deleted boolean NOT NULL DEFAULT false
);

CREATE TABLE system_state (
    key   text PRIMARY KEY,
    value jsonb NOT NULL
);
