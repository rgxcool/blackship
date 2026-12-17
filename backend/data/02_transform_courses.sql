-- Transform the staged legacy dumps into the current application schema.


BEGIN;

CREATE OR REPLACE FUNCTION pg_temp.norm_country(v text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE lower(btrim(coalesce(v, '')))
        WHEN 'aus'            THEN 'AUS'
        WHEN 'australia'      THEN 'AUS'
        WHEN 'kor'            THEN 'KOR'
        WHEN 'south korea'    THEN 'KOR'
        WHEN 'nzl'            THEN 'NZL'
        WHEN 'new zealand'    THEN 'NZL'
        WHEN 'gbr'            THEN 'GBR'
        WHEN 'united kingdom' THEN 'GBR'
        WHEN 'ita'            THEN 'ITA'
        WHEN 'italy'          THEN 'ITA'
        WHEN 'usa'            THEN 'USA'
        WHEN 'united states'  THEN 'USA'
        WHEN 'can'            THEN 'CAN'
        WHEN 'canada'         THEN 'CAN'
        WHEN 'ind'            THEN 'IND'
        WHEN 'india'          THEN 'IND'
        WHEN 'npl'            THEN 'NPL'
        WHEN 'nepal'          THEN 'NPL'
        WHEN 'deu'            THEN 'DEU'
        WHEN 'germany'        THEN 'DEU'
        WHEN 'bel'            THEN 'BEL'
        WHEN 'belgium'        THEN 'BEL'
        WHEN 'ata'            THEN 'ATA'
        WHEN 'antarctica'     THEN 'ATA'
        WHEN 'ala'            THEN 'ALA'
        WHEN 'åland islands'  THEN 'ALA'  -- lower() in a UTF-8 locale
        WHEN 'Åland islands'  THEN 'ALA'  -- lower() in the C locale
        WHEN 'aland islands'  THEN 'ALA'
    END
$$;

CREATE OR REPLACE FUNCTION pg_temp.currency_country(v text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE upper(btrim(coalesce(v, '')))
        WHEN 'AUD' THEN 'AUS'
        WHEN 'AAD' THEN 'AUS'   -- typo found in the source data
        WHEN 'NZD' THEN 'NZL'
        WHEN 'GBP' THEN 'GBR'
        WHEN 'KRW' THEN 'KOR'
        WHEN 'EUR' THEN 'ITA'
        WHEN 'USD' THEN 'USA'
        WHEN 'CAD' THEN 'CAN'
        WHEN 'INR' THEN 'IND'
        WHEN 'NPR' THEN 'NPL'
    END
$$;

-- Cast text to jsonb without aborting the whole import on one bad value.
CREATE OR REPLACE FUNCTION pg_temp.safe_jsonb(v text) RETURNS jsonb
LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
    IF v IS NULL OR btrim(v) = '' OR lower(btrim(v)) = 'null' THEN
        RETURN NULL;
    END IF;
    RETURN v::jsonb;
EXCEPTION WHEN others THEN
    RETURN NULL;
END;
$$;

-- Parse a numeric value, tolerating thousands separators ("63,600").
CREATE OR REPLACE FUNCTION pg_temp.safe_numeric(v text) RETURNS numeric
LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE
    cleaned text;
BEGIN
    cleaned := regexp_replace(btrim(coalesce(v, '')), ',', '', 'g');
    IF cleaned ~ '^-?[0-9]+(\.[0-9]+)?$' THEN
        RETURN cleaned::numeric;
    END IF;
    RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION pg_temp.map_obj(inst text, j jsonb) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE
        WHEN j IS NULL OR jsonb_typeof(j) <> 'object' OR j = '{}'::jsonb
            THEN '{}'::jsonb
        ELSE jsonb_build_object(inst, j)
    END
$$;

CREATE OR REPLACE FUNCTION pg_temp.map_arr(inst text, j jsonb) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE
        WHEN j IS NULL OR jsonb_typeof(j) <> 'array' OR jsonb_array_length(j) = 0
            THEN '{}'::jsonb
        ELSE jsonb_build_object(inst, j)
    END
$$;

CREATE OR REPLACE FUNCTION pg_temp.map_text(inst text, v text) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE
        WHEN NULLIF(btrim(coalesce(v, '')), '') IS NULL THEN '{}'::jsonb
        ELSE jsonb_build_object(inst, v)
    END
$$;

CREATE OR REPLACE FUNCTION pg_temp.map_bool(inst text, v boolean) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
    SELECT jsonb_build_object(inst, COALESCE(v, false))
$$;

-- ---------------------------------------------------------------------------
-- 0. Source guards
-- ---------------------------------------------------------------------------

DO $$
DECLARE
    n int;
    bad text;
BEGIN
    -- Every course must have a matching university row.
    SELECT count(*) INTO n
    FROM (SELECT DISTINCT university_id FROM legacy_import.as__courses) c
    WHERE NOT EXISTS (
        SELECT 1 FROM legacy_import.as__universities u WHERE u.id = c.university_id
    );
    IF n > 0 THEN
        RAISE EXCEPTION
            'as__courses references % university_id(s) missing from as__universities; load the university dump first', n;
    END IF;

    -- Both dumps must belong to exactly one legacy enterprise/tenant.
    SELECT string_agg(DISTINCT institution_id, ',') INTO bad
    FROM (
        SELECT institution_id FROM legacy_import.as__universities
        UNION ALL
        SELECT institution_id FROM legacy_import.as__courses
    ) s
    WHERE institution_id IS NULL OR btrim(institution_id) = '';
    IF bad IS NOT NULL THEN
        RAISE EXCEPTION 'source rows without an institution_id: %', bad;
    END IF;

    -- Primary keys in the dumps must be unique.
    SELECT count(*) INTO n
    FROM (SELECT id FROM legacy_import.as__universities GROUP BY id HAVING count(*) > 1) d;
    IF n > 0 THEN
        RAISE EXCEPTION 'duplicate university ids in the source dump: %', n;
    END IF;

    SELECT count(*) INTO n
    FROM (SELECT id FROM legacy_import.as__courses GROUP BY id HAVING count(*) > 1) d;
    IF n > 0 THEN
        RAISE EXCEPTION 'duplicate course ids in the source dump: %', n;
    END IF;

    -- Required target fields must be present.
    SELECT count(*) INTO n FROM legacy_import.as__universities
    WHERE name IS NULL OR btrim(name) = '' OR slug IS NULL OR btrim(slug) = '';
    IF n > 0 THEN
        RAISE EXCEPTION 'universities with an empty name/slug: %', n;
    END IF;

    SELECT count(*) INTO n FROM legacy_import.as__courses
    WHERE course_name IS NULL OR btrim(course_name) = ''
       OR slug IS NULL OR btrim(slug) = ''
       OR university_id IS NULL OR btrim(university_id) = '';
    IF n > 0 THEN
        RAISE EXCEPTION 'courses with an empty course_name/slug/university_id: %', n;
    END IF;
END;
$$;

-- ---------------------------------------------------------------------------
-- 1. Typed / parsed view of the course rows
-- ---------------------------------------------------------------------------

CREATE TEMP TABLE legacy_c ON COMMIT DROP AS
WITH parsed AS (
    SELECT
        a.id,
        a.created_at::timestamptz                                        AS created_at,
        a.updated_at::timestamptz                                        AS updated_at,
        NULLIF(a.deleted_at, 'NULL')::timestamptz                        AS deleted_at,
        a.university_id,
        a.institution_id,
        a.course_name,
        a.description,
        a.level,
        a.criteria,
        a.fee_currency,
        a.yearly_fee,
        a.semester_fee,
        a.course_period,
        a.application_fee,
        a.intake,
        a.annual_living_cost,
        a.course_code,
        a.language,
        a.slug,
        a.degree,
        a.discipline,
        a.scholarship,
        a.service_fee,
        a.period,
        NULLIF(a.start_date, 'NULL')::timestamptz                       AS start_date,
        a.about,
        NULLIF(a.next_start_date, 'NULL')::timestamptz                  AS next_start_date,
        NULLIF(a.duration, '')::int                                     AS duration,
        a.duration_unit,
        NULLIF(a.deadline, 'NULL')::timestamptz                         AS deadline,
        COALESCE(a.is_online, '0')                                      AS is_online,
        COALESCE(a.is_verified, '0')                                    AS is_verified,
        COALESCE(a.is_featured, '0')                                    AS is_featured,
        pg_temp.safe_jsonb(a.course_identity)                           AS ci,
        pg_temp.safe_jsonb(a.intakes)                                   AS intakes_j,
        pg_temp.safe_jsonb(a.tuition_fees)                              AS tuition_j,
        pg_temp.safe_jsonb(a.application_fee_waiver)                    AS afw_j,
        pg_temp.safe_jsonb(a.requirement_overrides)                     AS req_j,
        pg_temp.safe_jsonb(a.scholarships)                              AS sch_j,
        pg_temp.safe_jsonb(a.document_checklist_detail)                 AS doc_j,
        pg_temp.safe_jsonb(a.course_progression_and_pathway)            AS path_j,
        pg_temp.safe_jsonb(a.campus_locations_detail)                   AS campus_j,
        pg_temp.safe_jsonb(a.marquee_detail)                            AS marquee_j,
        COALESCE(a.is_publish_to_provider_hub, '0')                     AS is_publish_to_provider_hub,
        COALESCE(a.is_published, '0')                                   AS is_published
    FROM legacy_import.as__courses a
),
derived AS (
    SELECT
        p.*,
        pg_temp.safe_numeric(p.scholarship)                             AS sch_num,
        CASE
            WHEN jsonb_typeof(p.sch_j) = 'array' AND jsonb_array_length(p.sch_j) > 0
                THEN p.sch_j
        END                                                             AS sch_items,
        (SELECT pg_temp.safe_numeric(COALESCE(e->>'flat_amount', e->>'percentage'))
           FROM jsonb_array_elements(CASE WHEN jsonb_typeof(p.sch_j) = 'array'
                                          THEN p.sch_j ELSE '[]'::jsonb END) e
          WHERE e->>'scholarship_type' = 'percentage'
          LIMIT 1)                                                      AS explicit_pct,
        (SELECT pg_temp.safe_numeric(COALESCE(e->>'flat_amount', e->>'percentage'))
           FROM jsonb_array_elements(CASE WHEN jsonb_typeof(p.sch_j) = 'array'
                                          THEN p.sch_j ELSE '[]'::jsonb END) e
          WHERE e->>'scholarship_type' = 'flat_amount'
          LIMIT 1)                                                      AS explicit_amt,
        pg_temp.safe_numeric(p.tuition_j->'fee_per_year'->>'fee')       AS tuition_amount,
        NULLIF(btrim(p.tuition_j->'fee_per_year'->>'currency'), '')     AS tuition_currency
    FROM parsed p
)
SELECT
    d.*,
    -- Explicit structured type wins. A positive numeric value with no usable
    -- structured item is inferred: <= 100 is treated as a percentage, larger
    -- values as a flat amount. The untouched source value is kept in the map.
    COALESCE(d.explicit_pct,
             CASE WHEN d.explicit_amt IS NULL
                   AND d.sch_num > 0 AND d.sch_num <= 100
                  THEN d.sch_num END)
                                                                    AS sch_percentage,
    COALESCE(d.explicit_amt,
             CASE WHEN d.explicit_pct IS NULL
                   AND d.sch_num > 100
                  THEN d.sch_num END)                               AS sch_amount,
    (
        COALESCE(d.sch_num, 0) > 0
        OR d.explicit_pct IS NOT NULL
        OR d.explicit_amt IS NOT NULL
        OR EXISTS (
            SELECT 1
            FROM jsonb_array_elements(COALESCE(d.sch_items, '[]'::jsonb)) e
            WHERE NULLIF(btrim(COALESCE(e->>'scholarship_notes', '')), '') IS NOT NULL
        )
    )                                                               AS has_scholarship,
    (
        jsonb_typeof(d.tuition_j) = 'object'
        AND d.tuition_j <> '{}'::jsonb
    )                                                               AS has_tuition
FROM derived d;

-- ---------------------------------------------------------------------------
-- 2. Typed / parsed view of the university rows
-- ---------------------------------------------------------------------------

CREATE TEMP TABLE legacy_u ON COMMIT DROP AS
WITH parsed AS (
    SELECT
        a.id,
        a.created_at::timestamptz                                       AS created_at,
        a.updated_at::timestamptz                                       AS updated_at,
        NULLIF(a.deleted_at, 'NULL')::timestamptz                       AS deleted_at,
        a.name,
        COALESCE(NULLIF(btrim(a.slug), ''),
                 NULLIF(regexp_replace(lower(a.name), '[^a-z0-9]+', '-', 'g'), ''))
                                                                        AS base_slug,
        a.institution_id,
        COALESCE(a.is_verified, '0')                                    AS is_verified,
        COALESCE(a.is_published, '1')                                   AS is_published,
        a.institution_service_country_id,
        a.default_duration,
        a.default_stay_back_duration,
        a.link,
        a.description,
        a.about,
        a.location,
        a.state,
        a.email,
        pg_temp.safe_jsonb(a.properties)                                AS properties_j,
        pg_temp.safe_jsonb(a.approved_territories)                      AS approved_j,
        pg_temp.safe_jsonb(a.university_intakes)                        AS intakes_j,
        pg_temp.safe_jsonb(a.agreement_setup_detail)                    AS agreement_j,
        pg_temp.safe_jsonb(a.admission_information_detail)              AS admission_j,
        pg_temp.safe_jsonb(a.campus_locations_detail)                   AS campus_j,
        pg_temp.safe_jsonb(a.contact_detail)                            AS contacts_j,
        pg_temp.safe_jsonb(a.default_requirements_detail)               AS requirements_j,
        pg_temp.safe_jsonb(a.english_language_requirements_detail)      AS english_req_j,
        pg_temp.safe_jsonb(a.financial_requirements_detail)             AS financial_req_j,
        pg_temp.safe_jsonb(a.institution_profile_detail)                AS profile_j,
        pg_temp.safe_jsonb(a.standard_document_checklist_detail)        AS documents_j,
        pg_temp.safe_jsonb(a.level_of_study_offered_detail)             AS levels_j,
        pg_temp.safe_jsonb(a.marquee_detail)                            AS marquee_j,
        pg_temp.safe_jsonb(a.key_dates_detail)                          AS key_dates_j,
        COALESCE(a.is_publish_to_provider_hub, '0')                     AS is_publish_to_provider_hub,
        pg_temp.norm_country(a.country_iso3)                            AS iso_country,
        (
            SELECT pg_temp.norm_country(elem->>'country')
            FROM jsonb_array_elements(
                     COALESCE(pg_temp.safe_jsonb(a.campus_locations_detail), '[]'::jsonb)
                 ) AS elem
            WHERE pg_temp.norm_country(elem->>'country') IS NOT NULL
            LIMIT 1
        )                                                               AS campus_country
    FROM legacy_import.as__universities a
)
SELECT
    p.*,
    COALESCE(
        p.iso_country,
        p.campus_country,
        (SELECT MIN(pg_temp.currency_country(c.fee_currency))
           FROM legacy_import.as__courses c
          WHERE c.university_id = p.id),
        'AUS'
    )                                                                   AS resolved_country,
    -- The application models campuses as {name,is_main,state,city,area}.
    -- Normalise the legacy campus fields to that shape and keep the original
    -- object under "raw" so no source field is lost.
    COALESCE((
        SELECT jsonb_agg(jsonb_build_object(
            'name',    COALESCE(NULLIF(btrim(elem->>'campus_name'), ''),
                                NULLIF(btrim(elem->>'name'), ''), ''),
            'is_main', lower(COALESCE(elem->>'campus_type', '')) = 'main campus',
            'state',   COALESCE(elem->>'state', ''),
            'city',    COALESCE(elem->>'city', ''),
            'area',    COALESCE(elem->>'address', ''),
            'raw',     elem
        ))
        FROM jsonb_array_elements(
                 CASE WHEN jsonb_typeof(p.campus_j) = 'array'
                      THEN p.campus_j ELSE '[]'::jsonb END
             ) AS elem
    ), '[]'::jsonb)                                                      AS campuses_norm
FROM parsed p;

-- ---------------------------------------------------------------------------
-- 3. Country reference rows needed by the imported universities
-- ---------------------------------------------------------------------------

CREATE TEMP TABLE country_ref (
    country_iso  text PRIMARY KEY,
    currency_iso text,
    name         text
) ON COMMIT DROP;

INSERT INTO country_ref (country_iso, currency_iso, name) VALUES
    ('AUS', 'AUD', 'Australia'),
    ('GBR', 'GBP', 'United Kingdom'),
    ('CAN', 'CAD', 'Canada'),
    ('NZL', 'NZD', 'New Zealand'),
    ('NPL', 'NPR', 'Nepal'),
    ('USA', 'USD', 'United States'),
    ('KOR', 'KRW', 'South Korea'),
    ('ITA', 'EUR', 'Italy'),
    ('IND', 'INR', 'India'),
    ('DEU', 'EUR', 'Germany'),
    ('BEL', 'EUR', 'Belgium'),
    ('ATA', 'USD', 'Antarctica'),
    ('ALA', 'EUR', 'Åland Islands');

DO $$
DECLARE
    bad text;
BEGIN
    SELECT string_agg(DISTINCT u.resolved_country, ',') INTO bad
    FROM legacy_u u
    LEFT JOIN country_ref r ON r.country_iso = u.resolved_country
    WHERE r.country_iso IS NULL;

    IF bad IS NOT NULL THEN
        RAISE EXCEPTION 'no country row available for resolved ISO code(s): %', bad;
    END IF;
END;
$$;

INSERT INTO country (country_iso, currency_iso, name)
SELECT r.country_iso, r.currency_iso, r.name
FROM country_ref r
WHERE r.country_iso IN (SELECT DISTINCT resolved_country FROM legacy_u)
ON CONFLICT (country_iso) DO NOTHING;

-- ---------------------------------------------------------------------------
-- 4. Enterprise (the legacy dumps have no enterprise table)
-- ---------------------------------------------------------------------------

INSERT INTO enterprise (enterprise_id, name, slug, status)
SELECT DISTINCT
    institution_id,
    'Legacy institution ' || institution_id,
    'legacy-institution-' || lower(institution_id),
    'ACTIVE'
FROM legacy_u
WHERE institution_id IS NOT NULL
ON CONFLICT (enterprise_id) DO NOTHING;

-- ---------------------------------------------------------------------------
-- 5a. Match keys: the same rule as models.BuildMatchKey (sha256 of
--     "1|<lowercased, space-collapsed name>|<COUNTRY>"), so the directory's
--     duplicate check also covers imported rows. When the dump holds the same
--     university twice, only the first (by id) gets the real key; the others
--     keep a 'legacy:<id>' key so the import does not fail on the unique index.
-- ---------------------------------------------------------------------------

CREATE TEMP TABLE legacy_key ON COMMIT DROP AS
SELECT
    id,
    match_text,
    CASE WHEN row_number() OVER (PARTITION BY real_key ORDER BY id) = 1
         THEN real_key ELSE 'legacy:' || id END                         AS match_key
FROM (
    SELECT
        u.id,
        array_to_string(regexp_split_to_array(lower(btrim(u.name)), '\s+'), ' ') AS match_text,
        encode(sha256(convert_to('1|'
            || array_to_string(regexp_split_to_array(lower(btrim(u.name)), '\s+'), ' ')
            || '|' || upper(u.resolved_country), 'UTF8')), 'hex')       AS real_key
    FROM legacy_u u
) k;

DO $$
DECLARE
    d text;
BEGIN
    SELECT string_agg(id, ', ') INTO d FROM legacy_key WHERE match_key LIKE 'legacy:%';
    IF d IS NOT NULL THEN
        RAISE NOTICE 'duplicate universities in the dump (kept with a legacy key): %', d;
    END IF;
END $$;

-- ---------------------------------------------------------------------------
-- 5. Collision guard
-- ---------------------------------------------------------------------------

DO $$
DECLARE
    n int;
BEGIN
    SELECT count(*) INTO n
    FROM legacy_u u
    JOIN university x ON x.university_id = u.id
    JOIN legacy_key k ON k.id = u.id
    WHERE x.match_key NOT IN (k.match_key, 'legacy:' || u.id);
    IF n > 0 THEN
        RAISE EXCEPTION
            '% university id(s) already exist in the application table with a different origin; refusing to continue', n;
    END IF;

    SELECT count(*) INTO n
    FROM legacy_c c
    JOIN course x ON x.course_id = c.id
    WHERE x.university_id IS DISTINCT FROM c.university_id
       OR x.course_metadata->>'source_table' IS DISTINCT FROM 'as__courses';
    IF n > 0 THEN
        RAISE EXCEPTION
            '% course id(s) already exist in the application table with a different origin; refusing to continue', n;
    END IF;

    -- A pre-existing course could block a new legacy course via the
    -- (university_id, slug) unique index. That is not a duplicate import.
    SELECT count(*) INTO n
    FROM legacy_c c
    JOIN course x
      ON x.university_id = c.university_id
     AND x.slug = c.slug
     AND x.deleted_at IS NULL
     AND x.course_id <> c.id;
    IF n > 0 THEN
        RAISE EXCEPTION
            '% legacy course slug(s) collide with a different existing course', n;
    END IF;
END;
$$;

-- ---------------------------------------------------------------------------
-- 6. Universities
-- ---------------------------------------------------------------------------

INSERT INTO university (
    university_id, created_by_enterprise_id, created_by_enterprise_name,
    country_iso, is_asterconsult, name, match_version, match_key, match_text,
    slug, status, is_verified, logo_url, website, basic_description, email,
    location, state, institution_service_country_id, institution_id,
    default_duration, default_stay_back_duration, education_levels, campuses,
    university_info, properties,
    ownership_type, agreement_type, marquee_status, is_publish_to_provider_hub,
    indirect, direct_contract, agreement_details, marquee_details, requirements,
    english_requirements, financial_requirements, key_dates,
    counselling_territories, contacts, admission, intakes, profile, documents,
    created_at, updated_at, updated_version, deleted_at
)
SELECT
    u.id,
    u.institution_id,
    '',
    u.resolved_country,
    false,
    u.name,
    1,
    k.match_key,
    k.match_text,
    CASE
        -- Keep the source slug when it is unique both in the dump and in the
        -- application table; otherwise disambiguate with the preserved ID.
        WHEN (SELECT count(*) FROM legacy_u u2 WHERE u2.base_slug = u.base_slug) = 1
         AND NOT EXISTS (
             SELECT 1 FROM university x
             WHERE x.slug = u.base_slug AND x.deleted_at IS NULL
         )
            THEN u.base_slug
        ELSE u.base_slug || '-' || lower(u.id)
    END,
    CASE WHEN u.is_published = '0' THEN 'DRAFT' ELSE 'PUBLISHED' END,
    u.is_verified IN ('1', 't', 'true'),
    NULLIF(btrim(u.profile_j->>'institution_logo'), ''),
    NULLIF(btrim(u.link), ''),
    NULLIF(btrim(u.description), ''),
    NULLIF(btrim(u.email), ''),
    NULLIF(btrim(u.location), ''),
    NULLIF(btrim(u.state), ''),
    NULLIF(btrim(u.institution_service_country_id), ''),
    NULLIF(btrim(u.institution_id), ''),
    NULLIF(btrim(u.default_duration), ''),
    NULLIF(btrim(u.default_stay_back_duration), ''),
    COALESCE((
        SELECT array_agg(DISTINCT btrim(elem->>'study_name'))
        FROM jsonb_array_elements(COALESCE(u.levels_j, '[]'::jsonb)) AS elem
        WHERE NULLIF(btrim(elem->>'study_name'), '') IS NOT NULL
    ), '{}'::text[]),
    u.campuses_norm,
    jsonb_strip_nulls(jsonb_build_object(
        'about',                NULLIF(btrim(u.about), ''),
        'approved_territories', COALESCE(u.approved_j, '[]'::jsonb)
    )),
    COALESCE(u.properties_j, '{}'::jsonb),
    -- The application models ownership_type as direct/dependent. The legacy
    pg_temp.map_text(u.institution_id,
        CASE lower(COALESCE(u.agreement_j->>'agreement_setup_id', ''))
            WHEN 'direct'   THEN 'direct'
            WHEN 'indirect' THEN 'dependent'
        END),
    pg_temp.map_text(u.institution_id,
        lower(NULLIF(btrim(u.agreement_j->>'agreement_setup_id'), ''))),
    pg_temp.map_bool(u.institution_id,
                     lower(COALESCE(u.marquee_j->>'status', '')) = 'active'),
    pg_temp.map_bool(u.institution_id, u.is_publish_to_provider_hub IN ('1', 't', 'true')),
    CASE WHEN jsonb_typeof(u.agreement_j) = 'object' AND u.agreement_j <> '{}'::jsonb
         THEN jsonb_build_object(u.institution_id, jsonb_build_object(
             'indirect_super_agent_name', COALESCE(u.agreement_j->>'indirect_super_agent_name', ''),
             'indirect_super_agent_type', COALESCE(u.agreement_j->>'indirect_super_agent_type', '')
         ))
         ELSE '{}'::jsonb END,
    CASE WHEN jsonb_typeof(u.agreement_j) = 'object' AND u.agreement_j <> '{}'::jsonb
         THEN jsonb_build_object(u.institution_id, jsonb_build_object(
             'direct_institution_sub_type', COALESCE(u.agreement_j->>'direct_institution_sub_type', ''),
             'direct_group_consortium_name', COALESCE(u.agreement_j->>'direct_group_consortium_name', '')
         ))
         ELSE '{}'::jsonb END,
    pg_temp.map_obj(u.institution_id, u.agreement_j),
    pg_temp.map_obj(u.institution_id, u.marquee_j),
    pg_temp.map_obj(u.institution_id, u.requirements_j),
    pg_temp.map_arr(u.institution_id, u.english_req_j),
    pg_temp.map_obj(u.institution_id, u.financial_req_j),
    pg_temp.map_arr(u.institution_id, u.key_dates_j),
    pg_temp.map_arr(u.institution_id, u.approved_j),
    pg_temp.map_arr(u.institution_id, u.contacts_j),
    pg_temp.map_obj(u.institution_id, u.admission_j),
    pg_temp.map_arr(u.institution_id, u.intakes_j),
    pg_temp.map_obj(u.institution_id, u.profile_j),
    pg_temp.map_obj(u.institution_id, u.documents_j),
    u.created_at,
    u.updated_at,
    1,
    u.deleted_at
FROM legacy_u u
JOIN legacy_key k ON k.id = u.id
ON CONFLICT (university_id) DO NOTHING;

-- ---------------------------------------------------------------------------
-- 7. Courses
-- ---------------------------------------------------------------------------

INSERT INTO course (
    course_id, university_id, created_by_enterprise_id, is_asterconsult,
    course_name, course_code, slug, status, is_online, is_verified,
    level, level_code, degree, stream, faculty, faculty_code, course_language,
    duration, duration_unit, duration_months, course_period, interview_required,
    intake_months, fee_currency, start_date, next_start_date, deadline,
    basic_course_details, info, specialization, campus_location, tags, pathway,
    course_metadata, is_feature, is_publish_to_provider_hub, marquee, intakes,
    tuition_fee, application_fee_waiver, scholarship, requirement_overrides,
    document_checklist, created_at, updated_at, updated_version, deleted_at
)
SELECT
    c.id,
    c.university_id,
    c.institution_id,
    false,
    c.course_name,
    NULLIF(btrim(c.course_code), ''),
    c.slug,
    CASE WHEN c.is_published = '1' THEN 'PUBLISHED' ELSE 'DRAFT' END,
    c.is_online IN ('1', 't', 'true'),
    c.is_verified IN ('1', 't', 'true'),
    NULLIF(btrim(c.level), ''),
    NULLIF(btrim(c.ci->>'level_of_study_code'), ''),
    NULLIF(btrim(c.degree), ''),
    NULLIF(btrim(c.discipline), ''),
    NULLIF(btrim(c.ci->>'faculty'), ''),
    NULLIF(btrim(c.ci->>'faculty_code'), ''),
    NULLIF(btrim(c.language), ''),
    c.duration,
    NULLIF(btrim(c.duration_unit), ''),
    CASE
        WHEN c.duration IS NULL THEN NULL
        WHEN c.duration_unit = 'year' THEN (c.duration * 12)::smallint
        WHEN c.duration_unit IN ('month', 'months') THEN c.duration::smallint
    END,
    NULLIF(btrim(c.course_period), ''),
    lower(COALESCE(c.ci->>'interview_required', '')) LIKE 'yes%',
    COALESCE(
        (SELECT array_agg(DISTINCT btrim(m))
         FROM unnest(string_to_array(c.intake, ',')) AS t(m)
         WHERE btrim(m) <> ''),
        '{}'::text[]
    ),
    NULLIF(btrim(c.fee_currency), ''),
    c.start_date,
    c.next_start_date,
    c.deadline,
    jsonb_strip_nulls(jsonb_build_object(
        'description',        NULLIF(btrim(c.description), ''),
        'criteria',           NULLIF(btrim(c.criteria), ''),
        'application_fee',    NULLIF(btrim(c.application_fee), ''),
        'semester_fee',       NULLIF(btrim(c.semester_fee), ''),
        'yearly_fee',         NULLIF(btrim(c.yearly_fee), ''),
        'annual_living_cost', NULLIF(btrim(c.annual_living_cost), ''),
        'service_fee',        NULLIF(btrim(c.service_fee), ''),
        'period',             NULLIF(btrim(c.period), '')
    )),
    COALESCE(c.ci, '{}'::jsonb),
    CASE WHEN jsonb_typeof(c.ci->'specialization') = 'array'
         THEN c.ci->'specialization' ELSE '[]'::jsonb END,
    CASE WHEN jsonb_typeof(c.campus_j) = 'array'
         THEN c.campus_j ELSE '[]'::jsonb END,
    '[]'::jsonb,
    CASE WHEN jsonb_typeof(c.path_j) = 'object'
         THEN c.path_j ELSE '{}'::jsonb END,
    jsonb_strip_nulls(jsonb_build_object(
        'source_table',             'as__courses',
        'legacy_id',                c.id,
        'source_url',               NULLIF(btrim(c.about), ''),
        'legacy_course_period',     NULLIF(btrim(c.course_period), ''),
        'legacy_scholarship_value', NULLIF(btrim(c.scholarship), '')
    )),
    pg_temp.map_bool(c.institution_id, c.is_featured IN ('1', 't', 'true')),
    pg_temp.map_bool(c.institution_id, c.is_publish_to_provider_hub IN ('1', 't', 'true')),
    CASE WHEN jsonb_typeof(c.marquee_j) = 'object'
          AND (NULLIF(btrim(c.marquee_j->>'title'), '') IS NOT NULL
               OR NULLIF(btrim(c.marquee_j->>'status'), '') IS NOT NULL
               OR NULLIF(btrim(c.marquee_j->>'description'), '') IS NOT NULL)
         THEN jsonb_build_object(c.institution_id, c.marquee_j)
         ELSE '{}'::jsonb END,
    pg_temp.map_arr(c.institution_id, c.intakes_j),
    CASE WHEN c.has_tuition
         THEN jsonb_build_object(c.institution_id, jsonb_strip_nulls(jsonb_build_object(
             'amount',   c.tuition_amount,
             'currency', COALESCE(c.tuition_currency, NULLIF(btrim(c.fee_currency), '')),
             'period',   'per year',
             'raw',      c.tuition_j
         )))
         ELSE '{}'::jsonb END,
    pg_temp.map_obj(c.institution_id, c.afw_j),
    CASE WHEN c.has_scholarship
         THEN jsonb_build_object(c.institution_id, jsonb_strip_nulls(jsonb_build_object(
             'amount',              c.sch_amount,
             'percentage',          c.sch_percentage,
             'currency',            COALESCE(NULLIF(btrim(c.fee_currency), ''), c.tuition_currency),
             'source_numeric_value', NULLIF(c.sch_num, 0),
             'items',               c.sch_items
         )))
         ELSE '{}'::jsonb END,
    pg_temp.map_obj(c.institution_id, c.req_j),
    pg_temp.map_obj(c.institution_id, c.doc_j),
    c.created_at,
    c.updated_at,
    1,
    c.deleted_at
FROM legacy_c c
ON CONFLICT (course_id) DO NOTHING;

-- ---------------------------------------------------------------------------
-- 8. Critical post-insert validation (rolls back on failure)
-- ---------------------------------------------------------------------------

DO $$
DECLARE
    n int;
BEGIN
    SELECT count(*) INTO n
    FROM legacy_import.as__universities a
    LEFT JOIN university x ON x.university_id = a.id
    WHERE x.university_id IS NULL;
    IF n > 0 THEN
        RAISE EXCEPTION 'university import incomplete: % of % source rows missing',
            n, (SELECT count(*) FROM legacy_import.as__universities);
    END IF;

    SELECT count(*) INTO n
    FROM legacy_import.as__courses c
    LEFT JOIN course x
      ON x.course_id = c.id AND x.university_id = c.university_id
    WHERE x.course_id IS NULL;
    IF n > 0 THEN
        RAISE EXCEPTION 'course import incomplete: % of % source rows missing or attached to the wrong university',
            n, (SELECT count(*) FROM legacy_import.as__courses);
    END IF;

    -- Every imported course must point at a row from the legacy university dump.
    SELECT count(*) INTO n
    FROM legacy_import.as__courses c
    JOIN course x ON x.course_id = c.id
    LEFT JOIN legacy_import.as__universities u ON u.id = x.university_id
    WHERE u.id IS NULL;
    IF n > 0 THEN
        RAISE EXCEPTION '% imported course(s) reference a university outside the legacy dump', n;
    END IF;

    -- Every imported course must satisfy the owner check through its enterprise FK.
    SELECT count(*) INTO n
    FROM legacy_import.as__courses c
    JOIN course x ON x.course_id = c.id
    LEFT JOIN enterprise e ON e.enterprise_id = x.created_by_enterprise_id
    WHERE e.enterprise_id IS NULL;
    IF n > 0 THEN
        RAISE EXCEPTION '% imported course(s) reference a missing enterprise', n;
    END IF;

    -- Sanity-check the JSON columns we populate with arrays/objects.
    SELECT count(*) INTO n
    FROM legacy_import.as__courses c
    JOIN course x ON x.course_id = c.id
    WHERE jsonb_typeof(x.specialization) <> 'array'
       OR jsonb_typeof(x.campus_location) <> 'array'
       OR jsonb_typeof(to_jsonb(x.intake_months)) <> 'array'
       OR jsonb_typeof(x.tuition_fee) <> 'object'
       OR jsonb_typeof(x.scholarship) <> 'object';
    IF n > 0 THEN
        RAISE EXCEPTION '% imported course(s) have an unexpected JSON shape', n;
    END IF;
END;
$$;

-- ---------------------------------------------------------------------------
-- 8b. Activity log: one IMPORT entry per synced row. Rows that already have a
-- log entry are skipped, so running the import again adds nothing.
-- ---------------------------------------------------------------------------

INSERT INTO directory_log (entity_type, entity_id, university_id, action, version,
    owner_enterprise_id, actor_is_platform, actor_user_name, changes, changed_at)
SELECT 'university', t.university_id, t.university_id, 'IMPORT', t.updated_version,
       t.created_by_enterprise_id, true, 'Legacy import',
       jsonb_build_object(
           'name',   jsonb_build_object('new', t.name),
           'status', jsonb_build_object('new', t.status),
           'source', jsonb_build_object('new', 'as__universities')), now()
FROM university t
JOIN legacy_import.as__universities a ON a.id = t.university_id
WHERE NOT EXISTS (SELECT 1 FROM directory_log l
                  WHERE l.entity_type = 'university' AND l.entity_id = t.university_id);

INSERT INTO directory_log (entity_type, entity_id, university_id, action, version,
    owner_enterprise_id, actor_is_platform, actor_user_name, changes, changed_at)
SELECT 'course', t.course_id, t.university_id, 'IMPORT', t.updated_version,
       t.created_by_enterprise_id, true, 'Legacy import',
       jsonb_build_object(
           'name',   jsonb_build_object('new', t.course_name),
           'status', jsonb_build_object('new', t.status),
           'source', jsonb_build_object('new', 'as__courses')), now()
FROM course t
JOIN legacy_import.as__courses a ON a.id = t.course_id
WHERE NOT EXISTS (SELECT 1 FROM directory_log l
                  WHERE l.entity_type = 'course' AND l.entity_id = t.course_id);

-- ---------------------------------------------------------------------------
-- 9. Snapshot for the post-commit preservation check
-- ---------------------------------------------------------------------------

DROP TABLE IF EXISTS legacy_import.snapshot_before;
CREATE TABLE legacy_import.snapshot_before AS
SELECT 'university' AS tbl, university_id AS pk, md5(x::text) AS row_md5
FROM university x
UNION ALL
SELECT 'course', course_id, md5(x::text)
FROM course x
UNION ALL
SELECT 'enterprise', enterprise_id, md5(x::text)
FROM enterprise x
UNION ALL
SELECT 'country', country_iso, md5(x::text)
FROM country x;

-- ---------------------------------------------------------------------------
-- 10. Import summary
-- ---------------------------------------------------------------------------

SELECT 'source universities' AS metric, count(*)::text AS value
FROM legacy_import.as__universities
UNION ALL
SELECT 'source courses', count(*)::text
FROM legacy_import.as__courses
UNION ALL
SELECT 'imported universities', count(*)::text
FROM university
WHERE created_by_enterprise_id IN (SELECT enterprise_id FROM enterprise WHERE slug LIKE 'legacy-institution-%')
UNION ALL
SELECT 'imported courses', count(*)::text
FROM course
WHERE course_metadata->>'source_table' = 'as__courses'
UNION ALL
SELECT 'countries total', count(*)::text
FROM country
UNION ALL
SELECT 'enterprises total', count(*)::text
FROM enterprise;

COMMIT;
