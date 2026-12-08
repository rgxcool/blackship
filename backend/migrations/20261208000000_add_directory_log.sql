CREATE TABLE directory_log (
    log_id                bigserial PRIMARY KEY,
    entity_type           text NOT NULL CHECK (entity_type IN ('university', 'course')),
    entity_id             varchar(16) NOT NULL,
    university_id         varchar(16) NOT NULL,
    action                text NOT NULL CHECK (action IN ('CREATE', 'UPDATE', 'DELETE')),
    version               bigint NOT NULL,
    owner_enterprise_id   varchar(16),
    actor_enterprise_id   varchar(16),
    actor_enterprise_name text,
    actor_is_platform     boolean NOT NULL DEFAULT false,
    changes               jsonb NOT NULL DEFAULT '{}',
    changed_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX directory_log_entity_idx ON directory_log (entity_type, entity_id, log_id);
CREATE INDEX directory_log_actor_idx ON directory_log (actor_enterprise_id, changed_at);

-- CREATE entries for rows that already exist.
INSERT INTO directory_log (entity_type, entity_id, university_id, action, version,
    owner_enterprise_id, actor_enterprise_id, actor_enterprise_name, actor_is_platform, changed_at)
SELECT t.entity_type, t.entity_id, t.university_id, 'CREATE', 1,
       t.owner, t.owner, e.name, t.is_asterconsult, t.created_at
FROM (
    SELECT 'university' AS entity_type, university_id AS entity_id, university_id,
           created_by_enterprise_id AS owner, is_asterconsult, created_at FROM university
    UNION ALL
    SELECT 'course', course_id, university_id,
           created_by_enterprise_id, is_asterconsult, created_at FROM course
) t
LEFT JOIN enterprise e ON e.enterprise_id = t.owner;
