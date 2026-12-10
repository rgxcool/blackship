#!/bin/sh
# make logs / make log-changes  -> entity activity and field changes (directory_log)
# make app-logs                 -> application logs by level (app_log)
#   LEVEL=ERROR   show this level and above (DEBUG, INFO, WARN, ERROR)
#   MSG=text      message contains text
#   LIMIT=50      number of rows (default 20)

if [ "$1" = "app" ]; then
  docker exec -i centralize-directory-db \
    psql -U postgres -d centralize_directory \
    -v level="$LEVEL" -v msg="$MSG" -v lim="${LIMIT:-20}" <<SQL
SELECT log_id, logged_at, level, message, error, source, attributes
FROM app_log
WHERE (:'level' = '' OR level_no >= CASE upper(:'level')
        WHEN 'DEBUG' THEN -4 WHEN 'INFO' THEN 0 WHEN 'WARN' THEN 4 WHEN 'ERROR' THEN 8 END)
  AND (:'msg' = '' OR message ILIKE '%' || :'msg' || '%')
ORDER BY log_id DESC
LIMIT :lim;
SQL
  exit 0
fi

COLS="log_id, entity_type AS section, entity_id, action, version,
  actor_enterprise_id, actor_enterprise_name, changed_at,
  jsonb_pretty(changes) AS changes"

if [ "$1" = "changes" ]; then
  COLS="log_id, entity_type AS section, entity_id, action, version,
  jsonb_pretty(changes) AS changes"
fi

docker exec -i centralize-directory-db \
  psql -U postgres -d centralize_directory \
  -v type="$TYPE" -v id="$ID" -v eid="$EID" \
  -v lim="${LIMIT:-20}" <<SQL
SELECT $COLS
FROM directory_log
WHERE (:'type' = '' OR entity_type = :'type')
  AND (:'id' = '' OR entity_id = :'id')
  AND (:'eid' = '' OR actor_enterprise_id = :'eid')
ORDER BY log_id DESC
LIMIT :lim;
SQL
