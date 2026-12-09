# Legacy data import: `as__universities` / `as__courses`

This directory contains a one-off, additive migration of the legacy university
and course dumps into the current `centralize_directory` schema.

It is intentionally **not** an Atlas migration: it is an ad-hoc data import with
its own staging area, guards and verification.

## TL;DR

```bash
cd backend

# 1. Back up the real database first (non-destructive).
docker exec centralize-directory-db pg_dump -U postgres -Fc centralize_directory > /tmp/centralize_directory_before_legacy.dump

# 2. Run the import (safe to repeat).
make import-legacy

# 3. Optional: remove the staging schema after inspecting the report.
docker exec -i centralize-directory-db psql -U postgres -d centralize_directory -f - < data/04_cleanup.sql
```

The import never drops, truncates, updates or deletes an application table. It
only inserts new rows and never modifies existing ones.

## Files

| File | Purpose |
| --- | --- |
| `as__universities.sql` | Real legacy university dump (284 rows, 37 columns). |
| `as__courses.sql` | Real legacy course dump (2,854 rows, 50 columns). |
| `01_create_staging.sql` | Creates the isolated `legacy_import` schema and two all-text staging tables. |
| `02_transform_courses.sql` | Single-transaction transform: guards, inserts, post-insert validation, snapshot. |
| `03_verify.sql` | Post-commit report and hard verification checks. |
| `04_cleanup.sql` | Drops the `legacy_import` schema and import snapshot only. |
| `import_as_courses.sh` | Orchestrates create → load → transform → verify. |
| `LEGACY_MAPPING.md` | This document. |

## Pipeline

1. `01_create_staging.sql` creates `legacy_import.as__universities` and
   `legacy_import.as__courses`. Every staging column is `text`, because the
   dumps mix quoted strings, bare numbers and `NULL`.
2. The dumps are loaded with `search_path = legacy_import, public`, so the
   unqualified `INSERT INTO "as__universities"` / `"as__courses"` statements in
   the dumps land in staging, never in `public`.
3. `02_transform_courses.sql` runs everything inside one transaction:
   source guards, typed temp views, country/enterprise provisioning, ID
   collision guards, inserts, post-insert validation, and a snapshot of the
   pre-existing application rows.
4. `03_verify.sql` compares source vs target, checks associations, required
   fields, JSON shapes and proves the pre-existing rows are byte-for-byte
   unchanged.
5. `04_cleanup.sql` removes the staging schema when it is no longer needed.

## Legacy tenant / enterprise

Both dumps contain a single `institution_id`: `R0LGIWk2OBjGkL4o`.

The import:

- creates that row in `enterprise` if it does not exist;
- sets `created_by_enterprise_id = institution_id` on every imported university
  and course;
- sets `is_asterconsult = false` for all imported rows (they are
  enterprise-owned, not Asterconsult-owned);
- keys all private JSON maps by that enterprise ID, matching the application
  convention (for example `{"R0LGIWk2OBjGkL4o": ...}`).

## University mapping

Target table: `university`. Source rows: 284.

| Source | Target | Notes |
| --- | --- | --- |
| `id` | `university_id` | Preserved; source IDs are 16 characters. |
| `institution_id` | `created_by_enterprise_id`, `institution_id` | Also the JSON map key. |
| `name` | `name`, `match_text` | `match_text = lower(name)`. |
| `slug` | `slug` | Preserved unless it collides in the dump or the target; then `slug-<id>`. |
| `country_iso3` | `country_iso` | Normalised to ISO-3. Empty values fall back to a campus country, then a course currency, then `AUS`. |
| `is_published` | `status` | `'0'` → `DRAFT`; `'1'`/`NULL` → `PUBLISHED`. |
| `is_verified` | `is_verified` | `'1'` → `true`; `'0'`/`NULL` → `false`. |
| `institution_service_country_id` | `institution_service_country_id` | Raw. |
| `default_duration` | `default_duration` | Raw text. |
| `default_stay_back_duration` | `default_stay_back_duration` | Raw text. |
| `link` | `website` | Raw. |
| `description` | `basic_description` | Raw. |
| `email` | `email` | Raw (empty in this dataset). |
| `location` | `location` | Raw (empty in this dataset). |
| `state` | `state` | Raw (empty in this dataset). |
| `created_at` / `updated_at` / `deleted_at` | same | Preserved. |
| `properties` | `properties` | Raw JSONB. |
| `approved_territories` | `counselling_territories`, `university_info.approved_territories` | Preserved in both places. |
| `about` | `university_info.about` | Empty in this dataset. |
| `university_intakes` | `intakes` | Enterprise-keyed map. |
| `agreement_setup_detail` | `ownership_type`, `agreement_type`, `agreement_details`, `indirect`, `direct_contract` | `agreement_setup_id` `Direct` → `ownership_type` `direct`, `Indirect` → `dependent`; lower-cased value also stored in `agreement_type`; full object → `agreement_details`. |
| `admission_information_detail` | `admission` | Enterprise-keyed map. |
| `campus_locations_detail` | `campuses` | Normalised to `{name,is_main,state,city,area}`; the untouched object is kept under `raw`. |
| `contact_detail` | `contacts` | Enterprise-keyed map. |
| `default_requirements_detail` | `requirements` | Enterprise-keyed map. |
| `english_language_requirements_detail` | `english_requirements` | Enterprise-keyed map. |
| `financial_requirements_detail` | `financial_requirements` | Enterprise-keyed map. |
| `institution_profile_detail` | `profile`, `logo_url` | `institution_logo` → `logo_url`; the full object (including the source Public/Private/Community ownership) is preserved. |
| `standard_document_checklist_detail` | `documents` | Enterprise-keyed map. |
| `level_of_study_offered_detail` | `education_levels` | `text[]` of `study_name`. |
| `marquee_detail` | `marquee_details`, `marquee_status` | `status = Active` → boolean `true`; otherwise `false`. |
| `key_dates_detail` | `key_dates` | Enterprise-keyed map. |
| `is_publish_to_provider_hub` | `is_publish_to_provider_hub` | Boolean enterprise map (`'1'` → `true`). |

Generated values:

- `match_version = 1`
- `match_key = 'legacy:' || id`
- `match_text = lower(name)`
- `created_by_enterprise_name = ''` (not present in the source)
- `updated_version = 1`

Private maps are only created when the source value is non-empty, so an empty
source object does not masquerade as real data. `marquee_status` and
`is_publish_to_provider_hub` always contain a boolean.

## Course mapping

Target table: `course`. Source rows: 2,854.

| Source | Target | Notes |
| --- | --- | --- |
| `id` | `course_id` | Preserved; source IDs are 16 characters. |
| `university_id` | `university_id` | Preserved FK; verified against the university dump. |
| `institution_id` | `created_by_enterprise_id` | Owner/tenant and JSON map key. |
| `course_name` | `course_name` | Required. |
| `slug` | `slug` | Preserved; source `(university_id, slug)` is unique. |
| `is_published` | `status` | `'1'` → `PUBLISHED`; otherwise `DRAFT`. |
| `is_online` | `is_online` | `'1'` → `true`. |
| `is_verified` | `is_verified` | `'1'` → `true`. |
| `level` | `level` | Raw. |
| `course_identity.level_of_study_code` | `level_code` | Raw. |
| `degree` | `degree` | Raw (empty in this dataset). |
| `discipline` | `stream` | Raw. |
| `course_identity.faculty` / `faculty_code` | `faculty` / `faculty_code` | Raw. |
| `language` | `course_language` | Raw (empty in this dataset). |
| `duration` | `duration` | Integer years. |
| `duration_unit` | `duration_unit` | `year` (or empty). |
| `duration` × unit | `duration_months` | `year` → years × 12. |
| `course_period` | `course_period` | Raw legacy value (it contains a duration in years, e.g. `3`). Also kept in `course_metadata.legacy_course_period`. |
| `course_identity.interview_required` | `interview_required` | Any value starting with `yes` → `true`. |
| `intake` | `intake_months` | Comma-separated values → `text[]`. |
| `fee_currency` | `fee_currency` | Raw; one source typo `AAD` is preserved there. |
| `start_date` / `next_start_date` / `deadline` | same | Parsed timestamps (all empty in this dataset). |
| `description`, `criteria`, `application_fee`, `semester_fee`, `yearly_fee`, `annual_living_cost`, `service_fee`, `period` | `basic_course_details` | Keys are kept under their legacy names. |
| `course_identity` | `info` | Full object preserved. |
| `course_identity.specialization` | `specialization` | Preserved as the source array (array of objects). |
| `campus_locations_detail` | `campus_location` | Raw JSONB array. |
| `course_progression_and_pathway` | `pathway` | Raw object. |
| `is_featured` | `is_feature` | Boolean enterprise map. |
| `is_publish_to_provider_hub` | `is_publish_to_provider_hub` | Boolean enterprise map. |
| `marquee_detail` | `marquee` | Enterprise map, only when non-empty. |
| `intakes` | `intakes` | Enterprise map. |
| `tuition_fees` | `tuition_fee` | Normalised + raw; see below. |
| `application_fee_waiver` | `application_fee_waiver` | Enterprise map. |
| `scholarships`, `scholarship` | `scholarship` | Normalised + raw; see below. |
| `requirement_overrides` | `requirement_overrides` | Enterprise map. |
| `document_checklist_detail` | `document_checklist` | Enterprise map. |
| `created_at` / `updated_at` / `deleted_at` | same | Preserved. |
| `about` | `course_metadata.source_url` | The legacy field is a URL. |
| — | `tags` | Source has no tags; left as `[]`. |

Generated values:

- `course_metadata.source_table = 'as__courses'`
- `course_metadata.legacy_id = id`
- `course_metadata.legacy_course_period`, `legacy_scholarship_value` keep the
  raw legacy values for auditability.
- `updated_version = 1`

### Tuition normalisation

The API filters tuition on `tuition_fee -> <enterprise> ->> 'amount'`. The
legacy `tuition_fees` object has a different shape, so it is normalised to:

```json
{
  "R0LGIWk2OBjGkL4o": {
    "amount": 47320,
    "currency": "AUD",
    "period": "per year",
    "raw": { "fee_per_year": { "fee": "47320", "currency": "AUD" }, "application_fee": { "fee": "0", "currency": "AUD" }, "total_program_fee": { "fee": "189280", "currency": "AUD" } }
  }
}
```

`amount` comes from `tuition_fees.fee_per_year.fee` (thousands separators are
removed). The original object is retained under `raw`.

### Scholarship normalisation

`course.scholarship` is also expected to be an enterprise-keyed object with
`amount` / `percentage` fields (the filters read those keys). The legacy data
provides two overlapping sources:

1. `scholarships`: an array of structured items with an explicit
   `scholarship_type` (`flat_amount` or `percentage`).
2. `scholarship`: a scalar numeric-like value.

Rules:

- An explicit `percentage` item wins for `percentage`.
- An explicit `flat_amount` item wins for `amount`.
- Only when the structured array provides no value, the scalar is inferred:
  `<= 100` is treated as a percentage, larger values as a flat amount.
- The untouched structured array is stored as `items`, and the scalar is stored
  as `source_numeric_value`.
- No scholarship data at all → `{}` (so the "scholarship available" filter does
  not match every imported course).

Example:

```json
{
  "R0LGIWk2OBjGkL4o": {
    "amount": 4000,
    "currency": "GBP",
    "source_numeric_value": 4000,
    "items": [{ "condition": "merit_based", "flat_amount": "4000", "nature_duration": "performance_based_renewal", "scholarship_type": "flat_amount", "scholarship_notes": "" }]
  }
}
```

The source does not state whether a bare scalar such as `20` is a percentage or
a flat amount. The structured array is used when present; the `<= 100`
inference is documented here because it is the only reasonable interpretation
for unstructured values.

## Fields with no target mapping

The following source columns are **empty in every row** of this dataset, so no
data is lost. They are documented instead of being force-mapped:

### Courses

| Source column | Rows non-empty | Reason |
| --- | --- | --- |
| `commission` | 0 | No target course field; not populated in the source. |
| `curriculum` | 0 | No target field; not populated. |
| `properties` | 0 | No target field; not populated. |
| `intake_month` | 0 | `intake` is used for `intake_months`; this column is empty. |

`course_code`, `language`, `degree`, `period`, `start_date`,
`next_start_date` and `deadline` are mapped to target columns even though they
are empty here.

### Universities

| Source column | Rows non-empty | Reason |
| --- | --- | --- |
| `country` | 0 | `country_iso3` (plus campus/currency fallback) is authoritative. |
| `about` | 0 | Not populated; `description` is used for `basic_description`. |
| `university_unique_id` | 0 | Not populated. |

`email`, `location` and `state` are mapped to target columns even though they
are empty here.

### Audit fields kept in JSON

Some legacy fields are preserved verbatim inside JSON instead of being split
into columns: `course_identity`, `tuition_fees`, `scholarships`,
`campus_locations_detail`, `marquee_detail`, `application_fee_waiver`,
`requirement_overrides`, `document_checklist_detail`,
`course_progression_and_pathway` and all university detail objects. Nothing
from these objects is discarded.

## Idempotency and conflicts

- Legacy primary keys are preserved.
- Inserts use `ON CONFLICT DO NOTHING`, so running the import again is a no-op.
- Before inserting, the transform aborts if:
  - a source ID is duplicated;
  - a university ID already exists with a different `match_key`;
  - a course ID already exists with a different `university_id` or origin;
  - a legacy course slug collides with a different existing course;
  - a course references a missing university;
  - a required field is empty;
  - a required country row cannot be resolved.
- The whole transform is one transaction; any failure rolls back everything.
- After the inserts, the transform verifies that every source ID is present and
  that every course is attached to the correct university before it commits.

## Verification performed

`03_verify.sql` checks, and fails the run if any of these are broken:

1. Source vs imported counts (284 universities, 2,854 courses).
2. No missing source IDs.
3. No wrong course → university association.
4. No imported course attached to a non-legacy university.
5. Required fields and FK targets (`country`, `enterprise`) are present.
6. No duplicate `(university_id, slug)` among imported courses.
7. JSON columns have the expected array/object types.
8. Pre-existing rows are unchanged: for every row captured in
   `legacy_import.snapshot_before`, the row must still exist and its full-row
   `md5` must be identical.

The report also shows:

- the number of courses with tuition / scholarship / feature data;
- the status distribution;
- the enterprise and country rows involved.

## Rollback

- During the transform: any exception rolls back the whole transaction.
- After a successful import, restore the backup taken before the run:

```bash
docker exec -i centralize-directory-db pg_restore -U postgres -d centralize_directory --clean --if-exists < /tmp/centralize_directory_before_legacy.dump
```

Only do this if you explicitly want to undo the import; it is destructive to the
whole database and is outside the normal import flow.

## Known source quirks

- `institution_id` is a single tenant: `R0LGIWk2OBjGkL4o`.
- `fee_currency = 'AAD'` appears once (likely an `AUD` typo). It is preserved in
  `course.fee_currency` and normalised to `AUS` only for country inference.
- Campus country `ZZZ` is not a valid ISO code; it is skipped and the fallback
  country logic is used.
- `course_period` holds a duration in years (`3`, `1.5`, …), not a period label.
  It is preserved as-is and documented rather than reinterpreted.
- `course_identity.specialization` is an array of objects, not an array of
  strings; it is preserved unchanged.
- `campus_type` is inconsistent: most values are `Main Campus`, but some are
  city names or blank. Only `Main Campus` sets `is_main = true`; everything
  else is treated as a branch campus. The original value stays in `raw`.
- The source has two different notions of "ownership": the institution profile
  (`Public`/`Private`/`Community`) and the agent agreement (`Direct`/`Indirect`).
  The target `ownership_type` enum is `direct`/`dependent`, so the agreement
  value is mapped there; the institution-profile value remains in `profile`.
- 138 of the 284 universities have no courses in the course dump. They are
  still imported, because the university dump is authoritative.
