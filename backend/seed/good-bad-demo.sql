-- Demo for Summary: two partners update the same university at the same moment,
-- one with good data and one with junk. Local use only; made-up data.
-- Safe to run again: it only replaces "Good vs Bad University (Demo)".
BEGIN;
DELETE FROM course WHERE university_id IN (SELECT university_id FROM university WHERE name = 'Good vs Bad University (Demo)');
DELETE FROM university WHERE name = 'Good vs Bad University (Demo)';

INSERT INTO enterprise (enterprise_id, name, slug) VALUES
    ('demo-ent-good', 'Good Partner', 'demo-good-partner'), ('demo-ent-bad', 'Bad Partner', 'demo-bad-partner')
ON CONFLICT (enterprise_id) DO NOTHING;

INSERT INTO university (university_id, created_by_enterprise_id, created_by_enterprise_name, country_iso, name, slug,
    match_version, match_text, match_key, status, website, email, location, basic_description, education_levels, campuses, requirements, created_at, updated_at)
SELECT id, owner, owner_name, 'AUS', 'Good vs Bad University (Demo)', 'good-vs-bad-university-demo', 1, 'good vs bad university (demo)',
    encode(sha256(convert_to('1|good vs bad university (demo)|AUS', 'UTF8')), 'hex'), 'PUBLISHED', website, email, location, description,
    levels::text[], campuses::jsonb, jsonb_build_object(owner, requirements::jsonb), '2026-12-29 10:00+00', '2026-12-29 10:00+00'
FROM (VALUES
    ('demo-gb-good', 'demo-ent-good', 'Good Partner', 'https://www.good.example', 'admissions@good.example', 'Sydney, Australia',
     'A public university in Sydney known for nursing and business, with strong student support.', '{Bachelor,Master}',
     '[{"name": "City Campus", "city": "Sydney", "is_main": true}]', '{"minimum_cgpa": 2.8, "academic_notes": "<p>Year 12 or equivalent.</p>"}'),
    ('demo-gb-bad', 'demo-ent-bad', 'Bad Partner', 'asdf', '', 'sdfsdf',
     '<p>asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf asdfasdf</p>', '{asdf}',
     '[{"name": "sdfsdf", "city": "asdf", "is_main": true}]', '{"minimum_cgpa": 10, "academic_notes": "<p></p>"}')
) AS v(id, owner, owner_name, website, email, location, description, levels, campuses, requirements);

INSERT INTO course (course_id, university_id, created_by_enterprise_id, course_name, slug, status, level, fee_currency, tuition_fee, created_at, updated_at)
VALUES
    ('demo-gbc-good', 'demo-gb-good', 'demo-ent-good', 'Bachelor of Nursing', 'bachelor-of-nursing', 'PUBLISHED', 'Bachelor', 'AUD',
     '{"demo-ent-good": {"amount": 34000, "currency": "AUD"}}', '2026-12-29 10:00+00', '2026-12-29 10:00+00'),
    ('demo-gbc-bad', 'demo-gb-bad', 'demo-ent-bad', 'Bachelor of Nursing', 'bachelor-of-nursing', 'PUBLISHED', 'asdf', 'AUD',
     '{"demo-ent-bad": {"amount": 1, "currency": "AUD"}}', '2026-12-29 10:00+00', '2026-12-29 10:00+00');
COMMIT;
