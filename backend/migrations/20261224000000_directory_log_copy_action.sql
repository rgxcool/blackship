-- Allow the COPY action. IMPORT is already written by bulk imports but was never allowed.
ALTER TABLE directory_log DROP CONSTRAINT IF EXISTS directory_log_action_check;
ALTER TABLE directory_log ADD CONSTRAINT directory_log_action_check
    CHECK (action IN ('CREATE', 'UPDATE', 'DELETE', 'IMPORT', 'COPY'));