-- READ-ONLY report: duplicate universities and stale match keys.
--
-- Changes nothing (the transaction is READ ONLY and rolled back). Run it against
-- the directory DB, review the output, then decide which row to keep in each group:
--
--   psql "$DATABASE_URL" -f data/05_duplicate_report.sql
--
-- The recomputed key is the same rule as models.BuildMatchKey and 02_transform_courses.sql:
--   sha256("1|" || lowercased, space-collapsed name || "|" || UPPER(country_iso))

BEGIN READ ONLY;

-- u_calc (repeated as a CTE in each section: a read-only transaction cannot create views).

\echo
\echo '== 1. Summary =='
WITH u_calc AS (
SELECT
    u.university_id,
    u.name,
    u.slug,
    u.country_iso,
    u.match_key,
    u.created_at,
    u.created_by_enterprise_id,
    (SELECT count(*) FROM course c
      WHERE c.university_id = u.university_id AND c.deleted_at IS NULL)  AS courses,
    encode(sha256(convert_to('1|'
        || array_to_string(regexp_split_to_array(lower(btrim(u.name)), '\s+'), ' ')
        || '|' || upper(u.country_iso), 'UTF8')), 'hex')                  AS real_key
FROM university u
WHERE u.deleted_at IS NULL
)
SELECT
    count(*)                                                    AS live_universities,
    count(*) FILTER (WHERE match_key = real_key)                AS key_ok,
    count(*) FILTER (WHERE match_key LIKE 'legacy:%')           AS legacy_keys,
    count(*) FILTER (WHERE match_key <> real_key
                       AND match_key NOT LIKE 'legacy:%')       AS other_stale_keys
FROM u_calc;

\echo
\echo '== 2. Exact duplicates: same name + country once normalised (keep one, merge the rest) =='
\echo 'keep_hint = 1 for the suggested survivor: most courses, then oldest.'
WITH u_calc AS (
SELECT
    u.university_id,
    u.name,
    u.slug,
    u.country_iso,
    u.match_key,
    u.created_at,
    u.created_by_enterprise_id,
    (SELECT count(*) FROM course c
      WHERE c.university_id = u.university_id AND c.deleted_at IS NULL)  AS courses,
    encode(sha256(convert_to('1|'
        || array_to_string(regexp_split_to_array(lower(btrim(u.name)), '\s+'), ' ')
        || '|' || upper(u.country_iso), 'UTF8')), 'hex')                  AS real_key
FROM university u
WHERE u.deleted_at IS NULL
)
SELECT
    dense_rank() OVER (ORDER BY g.real_key)                     AS grp,
    row_number() OVER (PARTITION BY g.real_key
                       ORDER BY g.courses DESC, g.created_at)   AS keep_hint,
    g.university_id, g.name, g.country_iso, g.slug, g.courses,
    g.created_by_enterprise_id AS owner, g.created_at::date     AS created, g.match_key
FROM u_calc g
WHERE g.real_key IN (SELECT real_key FROM u_calc GROUP BY real_key HAVING count(*) > 1)
ORDER BY grp, keep_hint;

\echo
\echo '== 3. Likely duplicates: same country, names equal once underscores/punctuation are ignored =='
\echo '(e.g. University_Of_Roehampton vs University of Roehampton; the key does not catch these.)'
WITH u_calc AS (
SELECT
    u.university_id,
    u.name,
    u.slug,
    u.country_iso,
    u.match_key,
    u.created_at,
    u.created_by_enterprise_id,
    (SELECT count(*) FROM course c
      WHERE c.university_id = u.university_id AND c.deleted_at IS NULL)  AS courses,
    encode(sha256(convert_to('1|'
        || array_to_string(regexp_split_to_array(lower(btrim(u.name)), '\s+'), ' ')
        || '|' || upper(u.country_iso), 'UTF8')), 'hex')                  AS real_key
FROM university u
WHERE u.deleted_at IS NULL
), n AS (
    SELECT *, btrim(regexp_replace(lower(name), '[^a-z0-9]+', ' ', 'g')) AS loose
    FROM u_calc
)
SELECT
    dense_rank() OVER (ORDER BY country_iso, loose)             AS grp,
    university_id, name, country_iso, slug, courses, created_at::date AS created, match_key
FROM n
WHERE (country_iso, loose) IN (
        SELECT country_iso, loose FROM n GROUP BY 1, 2 HAVING count(DISTINCT real_key) > 1)
ORDER BY grp, courses DESC, created_at;

\echo
\echo '== 4. Rows whose stored match_key differs from the recomputed one (backfill candidates) =='
WITH u_calc AS (
SELECT
    u.university_id,
    u.name,
    u.slug,
    u.country_iso,
    u.match_key,
    u.created_at,
    u.created_by_enterprise_id,
    (SELECT count(*) FROM course c
      WHERE c.university_id = u.university_id AND c.deleted_at IS NULL)  AS courses,
    encode(sha256(convert_to('1|'
        || array_to_string(regexp_split_to_array(lower(btrim(u.name)), '\s+'), ' ')
        || '|' || upper(u.country_iso), 'UTF8')), 'hex')                  AS real_key
FROM university u
WHERE u.deleted_at IS NULL
)
SELECT university_id, name, country_iso, match_key AS stored_key, real_key AS should_be
FROM u_calc
WHERE match_key <> real_key
ORDER BY (match_key LIKE 'legacy:%') DESC, name
LIMIT 100;

\echo
\echo '== 5. Names that look unfinished (underscores, empty slug, missing country) =='
SELECT university_id, name, slug, country_iso
FROM university
WHERE deleted_at IS NULL
  AND (name LIKE '%\_%' ESCAPE '\' OR btrim(coalesce(slug, '')) = '' OR country_iso IS NULL)
ORDER BY name;

ROLLBACK;
