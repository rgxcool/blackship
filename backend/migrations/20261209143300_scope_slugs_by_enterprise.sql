DROP INDEX university_slug_key;
CREATE UNIQUE INDEX university_slug_key
    ON university (COALESCE(created_by_enterprise_id, ''), slug) WHERE deleted_at IS NULL;

DROP INDEX university_match_key_key;
CREATE UNIQUE INDEX university_match_key_key
    ON university (COALESCE(created_by_enterprise_id, ''), match_key) WHERE deleted_at IS NULL;

DROP INDEX course_university_slug_key;
CREATE UNIQUE INDEX course_university_slug_key
    ON course (COALESCE(created_by_enterprise_id, ''), university_id, slug) WHERE deleted_at IS NULL;

ALTER TABLE university_slug_alias DROP CONSTRAINT university_slug_alias_pkey;
ALTER TABLE university_slug_alias ADD COLUMN created_by_enterprise_id varchar(16) REFERENCES enterprise (enterprise_id);
UPDATE university_slug_alias AS alias
SET created_by_enterprise_id = university.created_by_enterprise_id
FROM university
WHERE university.university_id = alias.university_id;

CREATE UNIQUE INDEX university_slug_alias_slug_key
    ON university_slug_alias (COALESCE(created_by_enterprise_id, ''), slug);