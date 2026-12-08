-- Post-import verification and report.
--

\pset pager off
\echo '=== 1. Source vs imported counts ==='
SELECT 'universities' AS entity,
       (SELECT count(*) FROM legacy_import.as__universities) AS source_rows,
       (SELECT count(*) FROM university WHERE created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE slug LIKE 'legacy-institution-%')) AS imported_rows
UNION ALL
SELECT 'courses',
       (SELECT count(*) FROM legacy_import.as__courses),
       (SELECT count(*) FROM course WHERE course_metadata->>'source_table' = 'as__courses');

\echo '=== 2. Missing source IDs (must be empty) ==='
SELECT 'missing universities' AS check, a.id
FROM legacy_import.as__universities a
LEFT JOIN university x ON x.university_id = a.id
WHERE x.university_id IS NULL
UNION ALL
SELECT 'missing courses', c.id
FROM legacy_import.as__courses c
LEFT JOIN course x ON x.course_id = c.id AND x.university_id = c.university_id
WHERE x.course_id IS NULL;

\echo '=== 3. Course -> university association (must be empty) ==='
SELECT c.id AS course_id, c.university_id AS source_university, x.university_id AS imported_university
FROM legacy_import.as__courses c
JOIN course x ON x.course_id = c.id
WHERE x.university_id IS DISTINCT FROM c.university_id;

\echo '=== 4. Imported courses attached to a non-legacy university (must be 0) ==='
SELECT count(*) AS orphan_courses
FROM course x
LEFT JOIN legacy_import.as__universities u ON u.id = x.university_id
WHERE x.course_metadata->>'source_table' = 'as__courses'
  AND u.id IS NULL;

\echo '=== 5. Required fields and foreign keys ==='
SELECT
    (SELECT count(*) FROM university x
      WHERE x.created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE slug LIKE 'legacy-institution-%')
        AND (NULLIF(btrim(x.name), '') IS NULL
             OR NULLIF(btrim(x.slug), '') IS NULL
             OR NULLIF(btrim(x.match_key), '') IS NULL
             OR x.country_iso IS NULL)) AS bad_universities,
    (SELECT count(*) FROM course x
      WHERE x.course_metadata->>'source_table' = 'as__courses'
        AND (NULLIF(btrim(x.course_name), '') IS NULL
             OR NULLIF(btrim(x.slug), '') IS NULL
             OR x.university_id IS NULL
             OR x.created_by_enterprise_id IS NULL)) AS bad_courses,
    (SELECT count(*) FROM university x
      LEFT JOIN country c ON c.country_iso = x.country_iso
      WHERE x.created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE slug LIKE 'legacy-institution-%') AND c.country_iso IS NULL) AS universities_without_country,
    (SELECT count(*) FROM course x
      LEFT JOIN enterprise e ON e.enterprise_id = x.created_by_enterprise_id
      WHERE x.course_metadata->>'source_table' = 'as__courses'
        AND e.enterprise_id IS NULL) AS courses_without_enterprise;

\echo '=== 6. Duplicate natural keys among imported courses (must be 0) ==='
SELECT count(*) AS duplicate_university_slug
FROM (
    SELECT x.university_id, x.slug
    FROM course x
    WHERE x.course_metadata->>'source_table' = 'as__courses'
      AND x.deleted_at IS NULL
    GROUP BY x.university_id, x.slug
    HAVING count(*) > 1
) d;

\echo '=== 7. JSON shape of imported rows ==='
SELECT
    count(*) FILTER (WHERE jsonb_typeof(x.specialization) <> 'array')     AS bad_specialization,
    count(*) FILTER (WHERE jsonb_typeof(x.campus_location) <> 'array')    AS bad_campus_location,
    count(*) FILTER (WHERE jsonb_typeof(to_jsonb(x.intake_months)) <> 'array') AS bad_intake_months,
    count(*) FILTER (WHERE jsonb_typeof(x.tuition_fee) <> 'object')       AS bad_tuition_fee,
    count(*) FILTER (WHERE jsonb_typeof(x.scholarship) <> 'object')       AS bad_scholarship,
    count(*) FILTER (WHERE jsonb_typeof(x.info) <> 'object')              AS bad_info
FROM course x
WHERE x.course_metadata->>'source_table' = 'as__courses';

\echo '=== 8. Private map coverage (informational) ==='
SELECT
    count(*) FILTER (WHERE x.tuition_fee <> '{}'::jsonb)  AS courses_with_tuition,
    count(*) FILTER (WHERE x.scholarship <> '{}'::jsonb)  AS courses_with_scholarship,
    count(*) FILTER (WHERE x.is_feature <> '{}'::jsonb)   AS courses_with_feature_flag
FROM course x
WHERE x.course_metadata->>'source_table' = 'as__courses';

\echo '=== 9. Status distribution (informational) ==='
SELECT 'university' AS entity, x.status, count(*)
FROM university x
WHERE x.created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE slug LIKE 'legacy-institution-%')
GROUP BY x.status
UNION ALL
SELECT 'course', x.status, count(*)
FROM course x
WHERE x.course_metadata->>'source_table' = 'as__courses'
GROUP BY x.status
ORDER BY 1, 2;

\echo '=== 10. Pre-existing rows preserved (must all be 0) ==='
SELECT 'university' AS entity,
       count(*) FILTER (WHERE x.university_id IS NULL) AS missing,
       count(*) FILTER (WHERE x.university_id IS NOT NULL AND md5(x::text) <> s.row_md5) AS changed
FROM legacy_import.snapshot_before s
LEFT JOIN university x ON s.tbl = 'university' AND x.university_id = s.pk
WHERE s.tbl = 'university'
UNION ALL
SELECT 'course',
       count(*) FILTER (WHERE x.course_id IS NULL),
       count(*) FILTER (WHERE x.course_id IS NOT NULL AND md5(x::text) <> s.row_md5)
FROM legacy_import.snapshot_before s
LEFT JOIN course x ON s.tbl = 'course' AND x.course_id = s.pk
WHERE s.tbl = 'course'
UNION ALL
SELECT 'enterprise',
       count(*) FILTER (WHERE x.enterprise_id IS NULL),
       count(*) FILTER (WHERE x.enterprise_id IS NOT NULL AND md5(x::text) <> s.row_md5)
FROM legacy_import.snapshot_before s
LEFT JOIN enterprise x ON s.tbl = 'enterprise' AND x.enterprise_id = s.pk
WHERE s.tbl = 'enterprise'
UNION ALL
SELECT 'country',
       count(*) FILTER (WHERE x.country_iso IS NULL),
       count(*) FILTER (WHERE x.country_iso IS NOT NULL AND md5(x::text) <> s.row_md5)
FROM legacy_import.snapshot_before s
LEFT JOIN country x ON s.tbl = 'country' AND x.country_iso = s.pk
WHERE s.tbl = 'country';

\echo '=== 11. Enterprise and country rows created for the legacy tenant (informational) ==='
SELECT 'enterprise' AS entity, e.enterprise_id AS key, e.name AS label
FROM enterprise e
WHERE e.enterprise_id IN (SELECT DISTINCT institution_id FROM legacy_import.as__universities)
UNION ALL
SELECT 'country', c.country_iso, c.name
FROM country c
WHERE c.country_iso IN (
    SELECT DISTINCT u.country_iso
    FROM university u
    WHERE u.created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE slug LIKE 'legacy-institution-%')
)
ORDER BY 1, 2;

-- ---------------------------------------------------------------------------
-- Fail the run when any critical invariant is broken.
-- ---------------------------------------------------------------------------

DO $$
DECLARE
    missing_u              int;
    missing_c              int;
    wrong_assoc            int;
    orphan_c               int;
    empty_u                int;
    empty_c                int;
    orphan_country         int;
    orphan_enterprise      int;
    dup_slug               int;
    bad_json               int;
    missing_preexisting    int;
    changed_preexisting    int;
BEGIN
    SELECT count(*) INTO missing_u
    FROM legacy_import.as__universities a
    LEFT JOIN university x ON x.university_id = a.id
    WHERE x.university_id IS NULL;

    SELECT count(*) INTO missing_c
    FROM legacy_import.as__courses c
    LEFT JOIN course x ON x.course_id = c.id AND x.university_id = c.university_id
    WHERE x.course_id IS NULL;

    SELECT count(*) INTO wrong_assoc
    FROM legacy_import.as__courses c
    JOIN course x ON x.course_id = c.id
    WHERE x.university_id IS DISTINCT FROM c.university_id;

    SELECT count(*) INTO orphan_c
    FROM course x
    LEFT JOIN legacy_import.as__universities u ON u.id = x.university_id
    WHERE x.course_metadata->>'source_table' = 'as__courses'
      AND u.id IS NULL;

    SELECT count(*) INTO empty_u
    FROM university x
    WHERE x.created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE slug LIKE 'legacy-institution-%')
      AND (NULLIF(btrim(x.name), '') IS NULL
           OR NULLIF(btrim(x.slug), '') IS NULL
           OR x.country_iso IS NULL);

    SELECT count(*) INTO empty_c
    FROM course x
    WHERE x.course_metadata->>'source_table' = 'as__courses'
      AND (NULLIF(btrim(x.course_name), '') IS NULL
           OR NULLIF(btrim(x.slug), '') IS NULL
           OR x.university_id IS NULL
           OR x.created_by_enterprise_id IS NULL);

    SELECT count(*) INTO orphan_country
    FROM university x
    LEFT JOIN country c ON c.country_iso = x.country_iso
    WHERE x.created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE slug LIKE 'legacy-institution-%') AND c.country_iso IS NULL;

    SELECT count(*) INTO orphan_enterprise
    FROM course x
    LEFT JOIN enterprise e ON e.enterprise_id = x.created_by_enterprise_id
    WHERE x.course_metadata->>'source_table' = 'as__courses'
      AND e.enterprise_id IS NULL;

    SELECT count(*) INTO dup_slug
    FROM (
        SELECT x.university_id, x.slug
        FROM course x
        WHERE x.course_metadata->>'source_table' = 'as__courses'
          AND x.deleted_at IS NULL
        GROUP BY x.university_id, x.slug
        HAVING count(*) > 1
    ) d;

    SELECT count(*) INTO bad_json
    FROM course x
    WHERE x.course_metadata->>'source_table' = 'as__courses'
      AND (jsonb_typeof(x.specialization) <> 'array'
           OR jsonb_typeof(x.campus_location) <> 'array'
           OR jsonb_typeof(to_jsonb(x.intake_months)) <> 'array'
           OR jsonb_typeof(x.tuition_fee) <> 'object'
           OR jsonb_typeof(x.scholarship) <> 'object'
           OR jsonb_typeof(x.info) <> 'object');

    SELECT count(*) FILTER (
               WHERE (x.tbl = 'university' AND x.university_id IS NULL)
                  OR (x.tbl = 'course'     AND x.course_id IS NULL)
                  OR (x.tbl = 'enterprise' AND x.enterprise_id IS NULL)
                  OR (x.tbl = 'country'    AND x.country_iso IS NULL)
           )
    INTO missing_preexisting
    FROM (
        SELECT s.tbl, s.pk, s.row_md5,
               u.university_id, c.course_id, e.enterprise_id, co.country_iso
        FROM legacy_import.snapshot_before s
        LEFT JOIN university u ON s.tbl = 'university' AND u.university_id = s.pk
        LEFT JOIN course     c ON s.tbl = 'course'     AND c.course_id = s.pk
        LEFT JOIN enterprise e ON s.tbl = 'enterprise' AND e.enterprise_id = s.pk
        LEFT JOIN country    co ON s.tbl = 'country'    AND co.country_iso = s.pk
    ) x;

    SELECT count(*) INTO changed_preexisting
    FROM (
        SELECT s.tbl, s.pk, s.row_md5,
               md5(u::text) AS university_md5,
               md5(c::text) AS course_md5,
               md5(e::text) AS enterprise_md5,
               md5(co::text) AS country_md5
        FROM legacy_import.snapshot_before s
        LEFT JOIN university u ON s.tbl = 'university' AND u.university_id = s.pk
        LEFT JOIN course     c ON s.tbl = 'course'     AND c.course_id = s.pk
        LEFT JOIN enterprise e ON s.tbl = 'enterprise' AND e.enterprise_id = s.pk
        LEFT JOIN country    co ON s.tbl = 'country'    AND co.country_iso = s.pk
    ) x
    WHERE (x.tbl = 'university' AND x.university_md5 IS DISTINCT FROM x.row_md5)
       OR (x.tbl = 'course'     AND x.course_md5     IS DISTINCT FROM x.row_md5)
       OR (x.tbl = 'enterprise' AND x.enterprise_md5 IS DISTINCT FROM x.row_md5)
       OR (x.tbl = 'country'    AND x.country_md5    IS DISTINCT FROM x.row_md5);

    IF missing_u > 0 OR missing_c > 0 OR wrong_assoc > 0 OR orphan_c > 0
       OR empty_u > 0 OR empty_c > 0 OR orphan_country > 0 OR orphan_enterprise > 0
       OR dup_slug > 0 OR bad_json > 0
       OR missing_preexisting > 0 OR changed_preexisting > 0 THEN
        RAISE EXCEPTION
            'verification failed: missing_u=%, missing_c=%, wrong_assoc=%, orphan_c=%, empty_u=%, empty_c=%, orphan_country=%, orphan_enterprise=%, dup_slug=%, bad_json=%, missing_preexisting=%, changed_preexisting=%',
            missing_u, missing_c, wrong_assoc, orphan_c, empty_u, empty_c,
            orphan_country, orphan_enterprise, dup_slug, bad_json,
            missing_preexisting, changed_preexisting;
    END IF;

    RAISE NOTICE 'verification passed: % universities and % courses imported',
        (SELECT count(*) FROM legacy_import.as__universities),
        (SELECT count(*) FROM legacy_import.as__courses);
END;
$$;

\echo '=== Verification passed ==='
