-- Demo data for the Summary (compare) button: the same universities as recorded
-- by KEF, KIEC and Asterconsult. Fees and dates are made up. Local use only.
--
-- Run after "make seed":
--   docker exec -i centralize-directory-db psql -v ON_ERROR_STOP=1 -U postgres -d centralize_directory < seed/compare-demo.sql
--
-- Safe to run again: every university named "... (Demo)" is deleted first,
-- including copies made with the Copy button. To only remove the demo, run the
-- two DELETE statements.

BEGIN;

DELETE FROM course WHERE university_id IN (SELECT university_id FROM university WHERE name LIKE '% (Demo)');
DELETE FROM university WHERE name LIKE '% (Demo)';

INSERT INTO enterprise (enterprise_id, name, slug) VALUES ('ent0000000000007', 'KEF', 'kef')
ON CONFLICT (enterprise_id) DO NOTHING;

INSERT INTO university (university_id, created_by_enterprise_id, created_by_enterprise_name, is_asterconsult, country_iso,
    name, slug, match_version, match_text, match_key, status, website, email, location, basic_description,
    education_levels, campuses, university_info, requirements, english_requirements, created_at, updated_at)
SELECT id, owner, owner_name, owner IS NULL, iso, name, trim(both '-' from regexp_replace(lower(name), '[^a-z0-9]+', '-', 'g')),
    1, lower(name), encode(sha256(convert_to('1|' || lower(name) || '|' || iso, 'UTF8')), 'hex'), status, website, email, location, description,
    levels::text[], campuses::jsonb, info::jsonb,
    jsonb_build_object(COALESCE(owner, ''), requirements::jsonb), jsonb_build_object(COALESCE(owner, ''), english::jsonb), updated::timestamptz, updated::timestamptz
FROM (VALUES
    -- Coventry: many differences
    ('demo-cov-kef', 'ent0000000000007', 'KEF', 'GBR', 'Coventry University (Demo)', 'PUBLISHED',
     'https://www.coventry.ac.uk', NULL, 'Coventry, UK', 'A modern university known for engineering, design and strong links with industry.',
     '{Bachelor,Master}', '[{"name": "Coventry Campus", "city": "Coventry", "is_main": true}]', '{"established": 1992, "type": "Public"}',
     '{"min_gpa": 2.8, "max_study_gap_years": 5}', '{"ielts": 6.5, "pte": 59}', '2026-12-20'),
    ('demo-cov-kiec', 'ent0000000000003', 'KIEC Pvt Ltd', 'GBR', 'Coventry University (Demo)', 'PUBLISHED',
     'https://www.coventry.ac.uk', 'admissions@example.com', 'Coventry, UK', 'Friendly student city with affordable living costs and many scholarships.',
     '{Bachelor,Master,PhD}', '[{"name": "London Campus", "city": "London", "is_main": false}]', '{"established": 1992, "type": "Public"}',
     '{"min_gpa": 2.5, "max_study_gap_years": 5}', '{"ielts": 6.0, "pte": 59}', '2026-10-02'),
    -- Deakin: three sources, few differences
    ('demo-dea-kef', 'ent0000000000007', 'KEF', 'AUS', 'Deakin University (Demo)', 'PUBLISHED',
     'https://www.deakin.edu.au', NULL, 'Victoria, Australia', 'Known for flexible study and practical courses.',
     '{Bachelor,Master}', '[{"name": "Burwood", "city": "Melbourne", "is_main": true}]', '{"established": 1974}',
     '{"min_gpa": 2.6}', '{"ielts": 6.5}', '2026-11-15'),
    ('demo-dea-kiec', 'ent0000000000003', 'KIEC Pvt Ltd', 'AUS', 'Deakin University (Demo)', 'PUBLISHED',
     'https://www.deakin.edu.au', NULL, 'Victoria, Australia', 'Known for flexible study and practical courses.',
     '{Master,Bachelor}', '[{"name": "Waurn Ponds", "city": "Geelong", "is_main": false}]', '{"established": 1974}',
     '{"min_gpa": 2.6}', '{"ielts": 6.5}', '2026-12-01'),
    ('demo-dea-aster', NULL, '', 'AUS', 'Deakin University (Demo)', 'DRAFT',
     'https://www.deakin.edu.au', 'info@example.com', 'Victoria, Australia', NULL,
     '{Bachelor,Master}', '[{"name": "Burwood", "city": "Melbourne", "is_main": true}]', '{"established": 1974}',
     '{"min_gpa": 2.6}', '{"ielts": 6.5}', '2026-09-10'),
    -- Conestoga: both partners agree
    ('demo-con-kef', 'ent0000000000007', 'KEF', 'CAN', 'Conestoga College (Demo)', 'PUBLISHED',
     'https://www.conestogac.on.ca', NULL, 'Ontario, Canada', 'Career-focused college in Ontario.',
     '{Diploma}', '[{"name": "Doon", "city": "Kitchener", "is_main": true}]', '{}', '{"min_gpa": 2.4}', '{"ielts": 6.0}', '2026-12-05'),
    ('demo-con-kiec', 'ent0000000000003', 'KIEC Pvt Ltd', 'CAN', 'Conestoga College (Demo)', 'PUBLISHED',
     'https://www.conestogac.on.ca', NULL, 'Ontario, Canada', 'Career-focused college in Ontario.',
     '{Diploma}', '[{"name": "Doon", "city": "Kitchener", "is_main": true}]', '{}', '{"min_gpa": 2.4}', '{"ielts": 6.0}', '2026-12-06')
) AS v(id, owner, owner_name, iso, name, status, website, email, location, description, levels, campuses, info, requirements, english, updated);

INSERT INTO course (course_id, university_id, created_by_enterprise_id, is_asterconsult, course_name, slug, status, level,
    duration_months, fee_currency, intake_months, tuition_fee, scholarship, created_at, updated_at)
SELECT v.id, v.university_id, u.created_by_enterprise_id, u.is_asterconsult, v.name,
    trim(both '-' from regexp_replace(lower(v.name), '[^a-z0-9]+', '-', 'g')), u.status, v.level, v.months, v.currency, v.intakes::text[],
    jsonb_build_object(COALESCE(u.created_by_enterprise_id, ''), jsonb_build_object('amount', v.fee, 'currency', v.currency, 'period', 'per year')),
    CASE WHEN v.scholarship IS NULL THEN '{}' ELSE jsonb_build_object(COALESCE(u.created_by_enterprise_id, ''), jsonb_build_object('amount', v.scholarship)) END,
    u.created_at, u.updated_at
FROM (VALUES
    -- different fee, combined intakes, scholarship from one partner only
    ('demo-c-01', 'demo-cov-kef',   'Master of Business Administration', 'Master',   12, 'GBP', '{January,September}', 18500, NULL::int),
    ('demo-c-02', 'demo-cov-kiec',  'Master of Business Administration', 'Master',   12, 'GBP', '{May,September}',     19850, 2000),
    -- identical
    ('demo-c-03', 'demo-cov-kef',   'MSc Data Science',                  'Master',   12, 'GBP', '{September}',         18600, NULL),
    ('demo-c-04', 'demo-cov-kiec',  'MSc Data Science',                  'Master',   12, 'GBP', '{September}',         18600, NULL),
    -- one partner only
    ('demo-c-05', 'demo-cov-kef',   'BEng Mechanical Engineering',       'Bachelor', 36, 'GBP', '{September}',         19850, NULL),
    ('demo-c-06', 'demo-cov-kiec',  'BSc Nursing',                       'Bachelor', 36, 'GBP', '{September}',         17000, NULL),
    -- three sources, one with an old fee
    ('demo-c-07', 'demo-dea-kef',   'Master of Information Technology',  'Master',   24, 'AUD', '{March,July}',        39800, NULL),
    ('demo-c-08', 'demo-dea-kiec',  'Master of Information Technology',  'Master',   24, 'AUD', '{March,July}',        39800, NULL),
    ('demo-c-09', 'demo-dea-aster', 'Master of Information Technology',  'Master',   24, 'AUD', '{March,July}',        36400, NULL),
    -- identical
    ('demo-c-10', 'demo-con-kef',   'Diploma in Computer Programming',   'Diploma',  24, 'CAD', '{January,September}', 16000, NULL),
    ('demo-c-11', 'demo-con-kiec',  'Diploma in Computer Programming',   'Diploma',  24, 'CAD', '{January,September}', 16000, NULL)
) AS v(id, university_id, name, level, months, currency, intakes, fee, scholarship)
JOIN university u ON u.university_id = v.university_id;

COMMIT;
