\set ON_ERROR_STOP on
SET TIME ZONE 'UTC';
SET DateStyle TO 'ISO, YMD';
SET extra_float_digits TO 3;
CREATE TEMP TABLE transfer_summary (kind text, name text, row_count bigint, digest text);
DO $block$
DECLARE r record;
BEGIN
  FOR r IN
    SELECT n.nspname, c.relname, c.relkind
    FROM pg_catalog.pg_class c
    JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname NOT IN ('pg_catalog', 'information_schema')
      AND n.nspname NOT LIKE 'pg_toast%'
      AND n.nspname NOT LIKE 'pg_temp_%'
      AND c.relkind IN ('r', 'S')
    ORDER BY n.nspname, c.relname
  LOOP
    IF r.relkind = 'r' THEN
      EXECUTE format(
        'INSERT INTO transfer_summary SELECT ''table'', %L, count(*), encode(sha256(convert_to(coalesce(string_agg(to_jsonb(t)::text, E''\n'' ORDER BY to_jsonb(t)::text COLLATE "C"), ''''), ''UTF8'')), ''hex'') FROM %I.%I t',
        r.nspname || '.' || r.relname, r.nspname, r.relname);
    ELSE
      EXECUTE format(
        'INSERT INTO transfer_summary SELECT ''sequence'', %L, NULL, encode(sha256(convert_to(last_value::text || '':'' || is_called::text, ''UTF8'')), ''hex'') FROM %I.%I',
        r.nspname || '.' || r.relname, r.nspname, r.relname);
    END IF;
  END LOOP;
END
$block$;
SELECT kind || '|' || name || '|' || coalesce(row_count::text, '-') || '|' || digest
FROM transfer_summary ORDER BY kind COLLATE "C", name COLLATE "C";
