-- Slug and match key are unique per owner ('' = Asterconsult), so a university
-- can exist once for each enterprise and once for Asterconsult.
DROP INDEX university_slug_key;
CREATE UNIQUE INDEX university_slug_key
    ON university ((COALESCE(created_by_enterprise_id, '')), slug) WHERE deleted_at IS NULL;

DROP INDEX university_match_key_key;
CREATE UNIQUE INDEX university_match_key_key
    ON university ((COALESCE(created_by_enterprise_id, '')), match_key) WHERE deleted_at IS NULL;