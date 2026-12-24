CREATE TABLE directory_log (
    log_id                bigserial PRIMARY KEY,
    entity_type           text NOT NULL CHECK (entity_type IN ('university', 'course')),
    entity_id             varchar(16) NOT NULL,
    university_id         varchar(16) NOT NULL,
    action                text NOT NULL CHECK (action IN ('CREATE', 'UPDATE', 'DELETE', 'IMPORT', 'COPY')),
    version               bigint NOT NULL,
    owner_enterprise_id   varchar(16),
    actor_enterprise_id   varchar(16),
    actor_enterprise_name text,
    actor_is_platform     boolean NOT NULL DEFAULT false,
    actor_user_name       text,
    actor_email           text,
    actor_avatar          text,
    changes               jsonb NOT NULL DEFAULT '{}',
    changed_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX directory_log_entity_idx ON directory_log (entity_type, entity_id, log_id);
CREATE INDEX directory_log_actor_idx ON directory_log (actor_enterprise_id, changed_at);
