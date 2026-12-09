CREATE TABLE app_log (
    log_id     bigserial PRIMARY KEY,
    level      text NOT NULL CHECK (level IN ('DEBUG', 'INFO', 'WARN', 'ERROR')),
    level_no   smallint NOT NULL,
    message    text NOT NULL,
    error      text,
    attributes jsonb NOT NULL DEFAULT '{}',
    source     text,
    app_env    text,
    logged_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX app_log_level_idx ON app_log (level_no, logged_at DESC);
CREATE INDEX app_log_time_idx ON app_log (logged_at DESC);
