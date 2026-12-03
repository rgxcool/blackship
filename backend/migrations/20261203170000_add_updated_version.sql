ALTER TABLE university
    ADD COLUMN updated_version bigint NOT NULL DEFAULT 1;

ALTER TABLE course
    ADD COLUMN updated_version bigint NOT NULL DEFAULT 1;