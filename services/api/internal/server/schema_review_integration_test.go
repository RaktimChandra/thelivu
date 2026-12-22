package server

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Rules every migration must keep (database review, December 2026): row-level
// security on every table and a policy on each (or reached only through security-
// definer functions), a primary key on every table, an index for every foreign key,
// times with their zone, money never in floating point, and the app login kept away
// from the migration ledger and owning nothing.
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
	if l := list(`select c.relname::text from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and c.relkind = 'r'
		and not exists (select 1 from pg_constraint k where k.conrelid = c.oid and k.contype = 'p')`); len(l) > 0 {
		t.Errorf("tables without a primary key: %v", l)
	}
	// Clinics are in IST and servers in UTC: a time without its zone is read wrongly.
	if l := list(`select table_name || '.' || column_name from information_schema.columns
		where table_schema = 'public' and data_type = 'timestamp without time zone'`); len(l) > 0 {
		t.Errorf("timestamps without a time zone: %v", l)
	}
	// Money is exact: never a floating-point column.
	if l := list(`select table_name || '.' || column_name || ' ' || data_type from information_schema.columns
		where table_schema = 'public' and data_type in ('real', 'double precision')
		and column_name ~ '(amount|price|fee|total|paise|rupee|balance|tax|gst|tds|paid|due|value)'`); len(l) > 0 {
		t.Errorf("money in floating-point columns: %v", l)
	}
	// Row-level security with no policy refuses every row to the app: deliberate only
	// for tables reached through security-definer functions, which are listed here.
	if l := list(`select c.relname::text from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and c.relkind = 'r' and c.relrowsecurity
		and not exists (select 1 from pg_policy p where p.polrelid = c.oid)
		and c.relname not in (` + definerOnlyTables + `) order by 1`); len(l) > 0 {
		t.Errorf("tables with row-level security but no policy (the app can read nothing): %v", l)
	}
	// The app login owns nothing: row-level security does not bind a table's owner.
	if l := list(`select c.relname::text from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and pg_get_userbyid(c.relowner) = 'thelivu_app'`); len(l) > 0 {
		t.Errorf("objects owned by the app login: %v", l)
	}
}

// Tables the app reaches only through security-definer functions, so on purpose
// they have row-level security and no policy (the app login reads none of it).
const definerOnlyTables = `'client_errors', 'email_suppressions', 'job_runs', 'password_resets',
	'rate_windows', 'research_export_people', 'research_exports', 'security_events', 'security_failures',
	'staff_signins'`
