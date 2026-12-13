package records_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/acl"
	"github.com/ubgo/filesystem/records/audit"
	"github.com/ubgo/filesystem/records/egress"
	"github.com/ubgo/filesystem/records/quota"
	"github.com/ubgo/filesystem/records/recordstest"
	"github.com/ubgo/sqlb/contrib/migrate"
)

// The upgrade to the naming convention's names from a database the release before
// made. records v0.1.11 created and migrated every table in auto mode under
// its earlier name (fs_audit, fs_files_scope_created), with every owner's
// state rows in the central ledger and the numbered releases' ledgers
// completed; testdata/upgrade/v0.1.11 holds such a database for each
// engine, plain and under the app_ prefix, with every plugin installed and
// acl with WithLevelsPerSubject (gen/gen.sh writes them with that release).

// upgradePlugins is the plugins the fixtures were made with.
func upgradePlugins(t *testing.T) []records.Plugin {
	t.Helper()
	var out []records.Plugin
	for _, p := range allPlugins(t) {
		if p.Name() == acl.PluginName {
			p = acl.New(acl.WithLevelsPerSubject())
		}
		out = append(out, p)
	}
	return out
}

// formerTableNames is the default name each renamed table had before the naming
// convention; every other table kept its name.
var formerTableNames = map[string]string{
	"fs_audit":                 audit.TableNameAudit,
	"fs_audit_chain":           audit.TableNameChain,
	"fs_egress_daily":          egress.TableNameDaily,
	"fs_quota_usage":           quota.TableNameUsage,
	"fs_quota_uploader_usage":  quota.TableNameUploaderUsage,
	"fs_quota_dimension_usage": quota.TableNameDimensionUsage,
}

// renamedTo is the name table (a real name before the upgrade, under
// prefix) has after it.
func renamedTo(table, prefix string) string {
	if now, ok := formerTableNames[strings.TrimPrefix(table, prefix)]; ok {
		return prefix + now
	}
	return table
}

// TestUpgrade_NamingConventionRenamesInPlace is the first start of this release on a
// database records v0.1.11 made, on every engine, plain and prefixed: it
// renames each table and index to the convention's name in place and changes nothing
// else (every applied change is a rename, an addition of a later generation
// (isLaterAddition), or acl's one-time drop of the narrower key under its
// convention name, which finds nothing), keeps every row,
// leaves the database exactly as a fresh install of this release makes it
// (recordstest.Schema), and a second start writes nothing.
func TestUpgrade_NamingConventionRenamesInPlace(t *testing.T) {
	for _, config := range []struct{ tag, prefix string }{{"plain", ""}, {"app", "app_"}} {
		t.Run(config.tag, func(t *testing.T) {
			var opts []records.Option
			if config.prefix != "" {
				opts = append(opts, records.WithTablePrefix(config.prefix))
			}
			db := openDB(t)
			recordstest.LoadScript(t, db, filepath.Join("testdata", "upgrade", "v0.1.11", engine()+"-"+config.tag+".sql.gz"))
			filled := recordstest.SeedRows(t, db)
			if len(filled) != 25 {
				t.Fatalf("seeded %d tables, want the 25 of records and its plugins: %v", len(filled), filled)
			}
			s := autoStoreWith(t, db, upgradePlugins(t), opts...)
			cfg, err := s.MigrateConfig()
			must(t, err)
			cs, err := s.Contributions()
			must(t, err)
			plan, err := migrate.PlanDB(t.Context(), db, cfg, cs...)
			must(t, err)
			renames := map[string]bool{}
			for _, c := range plan {
				switch c.Kind {
				case migrate.ChangeRenameTable, migrate.ChangeRenameIndex:
					renames[c.Owner+": "+c.Object] = true
				}
			}
			// 6 tables and 33 indexes (acl's wider key, not its narrower one).
			if len(renames) != 6+33 {
				t.Errorf("the plan renames %d objects, want 39 (6 tables, 33 indexes)", len(renames))
			}

			res, err := s.Migrate(t.Context())
			if err != nil {
				t.Fatalf("the upgrade: %v", err)
			}
			if len(res.Findings) != 0 {
				t.Errorf("the upgrade left findings: %+v", res.Findings)
			}
			for _, c := range res.Applied {
				if renames[c.Owner+": "+c.Object] || isLaterAddition(c) || c.Object == `statement "acl_grants_drop_named_resource_key"` {
					continue
				}
				t.Errorf("the upgrade changed more than names: %s: %s (%s)", c.Owner, c.Object, c.Detail)
			}
			for _, table := range filled {
				if n := recordstest.CountRows(t, db, renamedTo(table, config.prefix)); n != 1 {
					t.Errorf("%s holds %d rows after the upgrade, want its 1", renamedTo(table, config.prefix), n)
				}
			}
			again, err := s.Migrate(t.Context())
			if err != nil || len(again.Applied) != 0 {
				t.Fatalf("a second start applied\n%s: %v", again.Applied.Text(), err)
			}

			fresh := openDB(t)
			if _, err := autoStoreWith(t, fresh, upgradePlugins(t), opts...).Migrate(t.Context()); err != nil {
				t.Fatalf("fresh install: %v", err)
			}
			if got, want := recordstest.Schema(t, db), recordstest.Schema(t, fresh); got != want {
				t.Errorf("the upgraded database differs from a fresh install:\n%s", lineDiff(got, want))
			}
		})
	}
}

// lineDiff is the lines of got and want that differ, each marked.
func lineDiff(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	var out []string
	for _, l := range g {
		if !slices.Contains(w, l) {
			out = append(out, "- upgraded "+l)
		}
	}
	for _, l := range w {
		if !slices.Contains(g, l) {
			out = append(out, "+ fresh    "+l)
		}
	}
	return strings.Join(out, "\n")
}
