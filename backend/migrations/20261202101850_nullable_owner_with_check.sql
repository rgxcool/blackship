-- Modify "course" table
ALTER TABLE "course" ADD CONSTRAINT "course_owner_check" CHECK ((is_asterconsult AND (created_by_enterprise_id IS NULL)) OR ((NOT is_asterconsult) AND (created_by_enterprise_id IS NOT NULL))), ALTER COLUMN "created_by_enterprise_id" DROP NOT NULL;
-- Modify "university" table
ALTER TABLE "university" ADD CONSTRAINT "university_owner_check" CHECK ((is_asterconsult AND (created_by_enterprise_id IS NULL)) OR ((NOT is_asterconsult) AND (created_by_enterprise_id IS NOT NULL))), ALTER COLUMN "created_by_enterprise_id" DROP NOT NULL;
