-- Add one randomized enterprise, university and course for local API testing.
-- Run after the schema migrations; the make target also loads base seed data.

BEGIN;

CREATE TEMP TABLE random_seed_fixture ON COMMIT DROP AS
SELECT
    left(replace(gen_random_uuid()::text, '-', ''), 16) AS enterprise_id,
    left(replace(gen_random_uuid()::text, '-', ''), 16) AS university_id,
    substr(replace(gen_random_uuid()::text, '-', ''), 1, 12) AS suffix;

INSERT INTO enterprise (enterprise_id, name, slug, status)
SELECT
    enterprise_id,
    'Random Test Enterprise ' || suffix,
    'random-test-enterprise-' || suffix,
    'ACTIVE'
FROM random_seed_fixture;

INSERT INTO university (
    university_id,
    created_by_enterprise_id,
    created_by_enterprise_name,
    country_iso,
    is_asterconsult,
    name,
    match_version,
    match_key,
    match_text,
    slug,
    status
)
SELECT
    fixture.university_id,
    fixture.enterprise_id,
    'Random Test Enterprise ' || fixture.suffix,
    'NPL',
    false,
    'Random Test University ' || fixture.suffix,
    1,
    md5('random-test-university|' || fixture.suffix),
    lower('Random Test University ' || fixture.suffix),
    'random-test-university-' || fixture.suffix,
    'PUBLISHED'
FROM random_seed_fixture AS fixture;

CREATE TEMP TABLE random_seed_courses ON COMMIT DROP AS
SELECT
    left(replace(gen_random_uuid()::text, '-', ''), 16) AS course_id,
    fixture.university_id,
    fixture.enterprise_id,
    fixture.suffix,
    course_data.course_name,
    course_data.course_code,
    course_data.course_slug,
    course_data.level,
    course_data.degree,
    course_data.stream,
    course_data.faculty,
    course_data.duration,
    course_data.duration_months,
    course_data.annual_fee,
    course_data.overview,
    course_data.entry_requirements
FROM random_seed_fixture AS fixture
CROSS JOIN (VALUES
    ('Bachelor of Data Science', 'BDS', 'bachelor-of-data-science', 'Bachelor Degree', 'Bachelor of Data Science', 'Data Science', 'School of Computing', 3, 36, 180000, 'Fake test programme covering statistics, machine learning and data engineering.', 'High school completion with mathematics'),
    ('Master of Business Administration', 'MBA', 'master-of-business-administration', 'Master Degree', 'Master of Business Administration', 'Business', 'School of Management', 2, 24, 240000, 'Fake test programme focused on leadership, finance and strategy.', 'Recognized bachelor degree and a statement of purpose'),
    ('Diploma of Nursing', 'DN', 'diploma-of-nursing', 'Diploma', 'Diploma of Nursing', 'Nursing', 'School of Health Sciences', 1, 12, 150000, 'Fake test programme introducing clinical practice and patient care.', 'High school completion with biology')
) AS course_data(course_name, course_code, course_slug, level, degree, stream, faculty, duration, duration_months, annual_fee, overview, entry_requirements);

INSERT INTO course (
    course_id,
    university_id,
    created_by_enterprise_id,
    is_asterconsult,
    course_name,
    course_code,
    slug,
    status,
    level,
    degree,
    stream,
    faculty,
    duration,
    duration_unit,
    duration_months,
    fee_currency,
    basic_course_details,
    tags,
    tuition_fee
)
SELECT
    course.course_id,
    course.university_id,
    course.enterprise_id,
    false,
    course.course_name,
    course.course_code || '-' || upper(course.suffix),
    course.course_slug || '-' || course.suffix,
    'PUBLISHED',
    course.level,
    course.degree,
    course.stream,
    course.faculty,
    course.duration,
    'years',
    course.duration_months,
    'NPR',
    jsonb_build_object(
        'overview', course.overview,
        'entry_requirements', course.entry_requirements,
        'study_mode', 'On campus'
    ),
    jsonb_build_array(course.stream, course.level, 'Test Data'),
    jsonb_build_object(
        course.enterprise_id,
        jsonb_build_object('amount', course.annual_fee, 'currency', 'NPR', 'period', 'per year')
    )
FROM random_seed_courses AS course;

SELECT
    fixture.enterprise_id,
    'Random Test Enterprise ' || fixture.suffix AS enterprise_name,
    fixture.university_id,
    'Random Test University ' || fixture.suffix AS university_name,
    course.course_id,
    course.course_name,
    course.course_code || '-' || upper(course.suffix) AS course_code
FROM random_seed_fixture AS fixture
JOIN random_seed_courses AS course USING (enterprise_id, university_id, suffix)
ORDER BY course.course_name;

COMMIT;