-- Imported universities and courses get their own activity log action.
ALTER TABLE directory_log DROP CONSTRAINT directory_log_action_check;
ALTER TABLE directory_log ADD CONSTRAINT directory_log_action_check
    CHECK (action IN ('CREATE', 'UPDATE', 'DELETE', 'IMPORT'));

-- university: relabel the CREATE entry that the directory_log migration backfilled
-- (it has no user and no field changes).
UPDATE directory_log l
SET action = 'IMPORT', actor_user_name = 'Legacy import', actor_is_platform = true,
    actor_enterprise_id = NULL, actor_enterprise_name = NULL,
    changes = jsonb_build_object(
           'name',   jsonb_build_object('new', t.name),
           'status', jsonb_build_object('new', t.status),
           'source', jsonb_build_object('new', 'as__universities'))
FROM university t
JOIN enterprise e ON e.enterprise_id = t.created_by_enterprise_id
WHERE l.entity_type = 'university' AND l.entity_id = t.university_id AND l.action = 'CREATE'
  AND l.changes = '{}' AND l.actor_user_name IS NULL
  AND e.slug LIKE 'legacy-institution-%' AND t.institution_id = t.created_by_enterprise_id;

-- university: add the entry for imported rows that have no CREATE or IMPORT entry.
INSERT INTO directory_log (entity_type, entity_id, university_id, action, version,
    owner_enterprise_id, actor_is_platform, actor_user_name, changes, changed_at)
SELECT 'university', t.university_id, t.university_id, 'IMPORT', 1,
       t.created_by_enterprise_id, true, 'Legacy import',
       jsonb_build_object(
           'name',   jsonb_build_object('new', t.name),
           'status', jsonb_build_object('new', t.status),
           'source', jsonb_build_object('new', 'as__universities')), t.created_at
FROM university t
JOIN enterprise e ON e.enterprise_id = t.created_by_enterprise_id
WHERE e.slug LIKE 'legacy-institution-%' AND t.institution_id = t.created_by_enterprise_id
  AND NOT EXISTS (SELECT 1 FROM directory_log l
                  WHERE l.entity_type = 'university' AND l.entity_id = t.university_id
                    AND l.action IN ('CREATE', 'IMPORT'));

-- course: relabel the CREATE entry that the directory_log migration backfilled
-- (it has no user and no field changes).
UPDATE directory_log l
SET action = 'IMPORT', actor_user_name = 'Legacy import', actor_is_platform = true,
    actor_enterprise_id = NULL, actor_enterprise_name = NULL,
    changes = jsonb_build_object(
           'name',   jsonb_build_object('new', t.course_name),
           'status', jsonb_build_object('new', t.status),
           'source', jsonb_build_object('new', 'as__courses'))
FROM course t
WHERE l.entity_type = 'course' AND l.entity_id = t.course_id AND l.action = 'CREATE'
  AND l.changes = '{}' AND l.actor_user_name IS NULL
  AND t.course_metadata->>'source_table' = 'as__courses';

-- course: add the entry for imported rows that have no CREATE or IMPORT entry.
INSERT INTO directory_log (entity_type, entity_id, university_id, action, version,
    owner_enterprise_id, actor_is_platform, actor_user_name, changes, changed_at)
SELECT 'course', t.course_id, t.university_id, 'IMPORT', 1,
       t.created_by_enterprise_id, true, 'Legacy import',
       jsonb_build_object(
           'name',   jsonb_build_object('new', t.course_name),
           'status', jsonb_build_object('new', t.status),
           'source', jsonb_build_object('new', 'as__courses')), t.created_at
FROM course t
WHERE t.course_metadata->>'source_table' = 'as__courses'
  AND NOT EXISTS (SELECT 1 FROM directory_log l
                  WHERE l.entity_type = 'course' AND l.entity_id = t.course_id
                    AND l.action IN ('CREATE', 'IMPORT'));