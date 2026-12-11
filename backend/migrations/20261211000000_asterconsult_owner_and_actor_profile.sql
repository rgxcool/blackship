-- Updated and deleted records are flagged is_asterconsult but keep their owner,
-- so only "no owner and not flagged" stays invalid.
ALTER TABLE "university" DROP CONSTRAINT "university_owner_check";
ALTER TABLE "university" ADD CONSTRAINT "university_owner_check" CHECK (is_asterconsult OR (created_by_enterprise_id IS NOT NULL));
ALTER TABLE "course" DROP CONSTRAINT "course_owner_check";
ALTER TABLE "course" ADD CONSTRAINT "course_owner_check" CHECK (is_asterconsult OR (created_by_enterprise_id IS NOT NULL));

-- Casdoor profile of the person who made the change.
ALTER TABLE "directory_log" ADD COLUMN "actor_email" text NULL;
ALTER TABLE "directory_log" ADD COLUMN "actor_avatar" text NULL;
