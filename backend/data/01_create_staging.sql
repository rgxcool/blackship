-- Staging tables for the legacy dumps.
--
-- The dumps were produced with `INSERT INTO "as__..." (...) VALUES ...`, so
-- psql needs tables with those exact names and columns before the files can be
-- loaded.
--
-- The staging tables live in a separate schema, `legacy_import`, so this
-- import can never replace or alter a public application table, even if a
-- table with the same name already exists there.
--
-- Every column is text on purpose:
--   * the dumps mix quoted strings, bare numbers and NULL for the same column;
--   * PostgreSQL can coerce bare literals into a text column;
--   * the real types (timestamptz, integer, boolean, jsonb) are applied in
--     02_transform_courses.sql, where bad values can be handled explicitly.
--
-- Run this file, then load the dumps, then run 02_transform_courses.sql.

CREATE SCHEMA IF NOT EXISTS legacy_import;

DROP TABLE IF EXISTS legacy_import.as__courses;
DROP TABLE IF EXISTS legacy_import.as__universities;

CREATE TABLE legacy_import.as__universities (
    id                                    text,
    created_at                            text,
    updated_at                            text,
    approved_territories                  text,
    deleted_at                            text,
    name                                  text,
    description                           text,
    country_iso3                          text,
    state                                 text,
    institution_id                        text,
    properties                            text,
    is_verified                           text,
    country                               text,
    university_unique_id                  text,
    is_published                          text,
    institution_service_country_id        text,
    location                              text,
    link                                  text,
    email                                 text,
    slug                                  text,
    about                                 text,
    university_intakes                    text,
    agreement_setup_detail                text,
    admission_information_detail          text,
    campus_locations_detail               text,
    contact_detail                        text,
    default_requirements_detail           text,
    default_duration                      text,
    default_stay_back_duration            text,
    english_language_requirements_detail  text,
    financial_requirements_detail         text,
    institution_profile_detail            text,
    standard_document_checklist_detail    text,
    level_of_study_offered_detail         text,
    marquee_detail                        text,
    key_dates_detail                      text,
    is_publish_to_provider_hub            text
);

CREATE TABLE legacy_import.as__courses (
    id                             text,
    created_at                     text,
    updated_at                     text,
    deleted_at                     text,
    university_id                  text,
    institution_id                 text,
    course_name                    text,
    description                    text,
    level                          text,
    criteria                       text,
    commission                     text,
    fee_currency                   text,
    yearly_fee                     text,
    semester_fee                   text,
    course_period                  text,
    application_fee                text,
    intake                         text,
    intake_month                   text,
    annual_living_cost             text,
    course_code                    text,
    properties                     text,
    language                       text,
    slug                           text,
    scholarship                    text,
    service_fee                    text,
    period                         text,
    start_date                     text,
    about                          text,
    curriculum                     text,
    degree                         text,
    discipline                     text,
    next_start_date                text,
    duration                       text,
    duration_unit                  text,
    deadline                       text,
    is_online                      text,
    is_verified                    text,
    is_featured                    text,
    course_identity                text,
    intakes                        text,
    tuition_fees                   text,
    application_fee_waiver         text,
    requirement_overrides          text,
    scholarships                   text,
    document_checklist_detail      text,
    course_progression_and_pathway text,
    campus_locations_detail        text,
    marquee_detail                 text,
    is_publish_to_provider_hub     text,
    is_published                   text
);
