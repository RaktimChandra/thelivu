package server

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Rules every migration must keep (database review, December 2026): row-level
// security on every table, an index for every foreign key, and the app login kept
// away from the migration ledger.
func TestIntegrationSchemaRules(t *testing.T) {
	ownerURL := os.Getenv("THELIVU_TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("THELIVU_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	owner, err := pgx.Connect(ctx, ownerURL)
	must(t, err)
	defer owner.Close(ctx)
	resetSchema(t, ctx, owner)
	list := func(q string) []string {
		rows, err := owner.Query(ctx, q)
		must(t, err)
		out, err := pgx.CollectRows(rows, pgx.RowTo[string])
		must(t, err)
		return out
	}
	if l := list(`select c.relname::text from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and c.relkind = 'r' and not c.relrowsecurity and c.relname <> 'schema_migrations'`); len(l) > 0 {
		t.Errorf("tables without row-level security: %v", l)
	}
	if l := list(`select conrelid::regclass::text || '(' || (select string_agg(attname, ',') from pg_attribute where attrelid = conrelid and attnum = any(conkey)) || ')'
		from pg_constraint c where contype = 'f' and not exists (select 1 from pg_index i where i.indrelid = c.conrelid
		and (i.indkey::int2[])[0:array_length(c.conkey, 1) - 1] @> c.conkey and c.conkey @> (i.indkey::int2[])[0:array_length(c.conkey, 1) - 1])`); len(l) > 0 {
		t.Errorf("foreign keys without an index: %v", l)
	}
	if l := list(`select privilege_type::text from information_schema.role_table_grants where grantee = 'thelivu_app' and table_name = 'schema_migrations'`); len(l) > 0 {
		t.Errorf("the app login may touch the migration ledger: %v", l)
	}
	// The app login owns nothing: row-level security does not bind a table's owner.
	if l := list(`select c.relname::text from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and pg_get_userbyid(c.relowner) = 'thelivu_app'`); len(l) > 0 {
		t.Errorf("objects owned by the app login: %v", l)
	}
}
