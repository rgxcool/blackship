-- Remove the isolated staging schema once the import has been verified.
--
-- This only drops `legacy_import`, which contains the staging tables and the
-- pre-import snapshot created by this import. It never touches an application
-- table.
--
-- Usage: psql ... -f 04_cleanup.sql

DROP SCHEMA IF EXISTS legacy_import CASCADE;
