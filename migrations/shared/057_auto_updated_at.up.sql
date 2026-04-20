-- Auto-updated_at triggers for all tables with an updated_at column
CREATE OR REPLACE FUNCTION shared.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE
    rec RECORD;
BEGIN
    FOR rec IN
        SELECT c.table_schema, c.table_name
        FROM information_schema.columns c
        JOIN information_schema.tables t
          ON c.table_schema = t.table_schema
         AND c.table_name = t.table_name
        WHERE c.column_name = 'updated_at'
          AND t.table_type = 'BASE TABLE'
          AND c.table_schema NOT IN ('pg_catalog', 'information_schema')
        ORDER BY c.table_schema, c.table_name
    LOOP
        EXECUTE format(
            'DROP TRIGGER IF EXISTS auto_updated_at ON %I.%I; CREATE TRIGGER auto_updated_at BEFORE UPDATE ON %I.%I FOR EACH ROW EXECUTE FUNCTION shared.set_updated_at();',
            rec.table_schema, rec.table_name,
            rec.table_schema, rec.table_name
        );
    END LOOP;
END $$;
