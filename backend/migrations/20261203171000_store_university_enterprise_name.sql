ALTER TABLE university
    ADD COLUMN created_by_enterprise_name text NOT NULL DEFAULT '';

UPDATE university AS u
SET created_by_enterprise_name = e.name
FROM enterprise AS e
WHERE u.created_by_enterprise_id = e.enterprise_id;

UPDATE university
SET created_by_enterprise_name = 'Asterconsult'
WHERE is_asterconsult AND created_by_enterprise_name = '';