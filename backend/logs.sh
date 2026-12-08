#!/bin/sh
COLS="log_id, entity_type, entity_id, action, version,
  actor_enterprise_id, actor_enterprise_name, changed_at"

if [ "$1" = "changes" ]; then
  COLS="log_id, entity_id, action, version,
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