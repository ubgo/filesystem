package records

import (
	"regexp"
	"strings"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/sqlb"
)

// ObjectPrefix starts the name of every table this module and its plugins
// create (fs_files, fs_acl_grants), and of every index a plugin names
// itself (Index.Name), and no other word of the SQL they write: no column,
// alias or keyword starts with it. WithTableNames relies on that
// invariant, so a plugin's own tables follow it too (a table named
// otherwise keeps its name under any mapping). An index named by the convention's rule
// (IndexName: fsfile_scope_created_at_id) follows its table's mapped name
// instead.
const ObjectPrefix = "fs_"

// MaxObjectNameBytes is the longest table or index name every engine
// keeps: Postgres keeps 63 bytes of an identifier and cuts the rest
// silently, which would make two long names one. A Store checks each name
// it creates against its own engine's limit (objectNameLimit): Postgres 63
// bytes, MySQL 64 characters, SQLite none, the limits sqlb's auto mode
// applies. A mapping whose names stay within MaxObjectNameBytes fits every
// engine.
const MaxObjectNameBytes = 63

// MaxTablePrefixBytes is the longest WithTablePrefix that fits whatever
// plugins are installed, on every engine: the longest table name the
// module ships (the folders plugin's fs_folder_folder_shortcuts, 26 bytes)
// plus the prefix stays within MaxObjectNameBytes. Index names do not
// bound it: an index name a prefix makes longer than MaxObjectNameBytes is
// shortened (IndexName). It is the bound to pick a prefix by, not a rule: a
// longer prefix is refused only when a name the Store actually creates
// passes its engine's limit. TestMaxTablePrefixFitsEveryName derives the
// bound from every declared table.
const MaxTablePrefixBytes = 37

// objectNameLimit is the longest table or index name engine keeps, in
// bytes, zero for none: Postgres 63 bytes, MySQL 64 characters (a mapped
// name is an ASCII identifier, so as many bytes), SQLite no limit. These
// are the limits contrib/migrate checks a declaration against.
func objectNameLimit(engine string) int {
	switch engine {
	case EnginePostgres:
		return MaxObjectNameBytes
	case EngineMySQL:
		return 64
	}
	return 0
}

// engineTitle is engine as a sentence names it.
func engineTitle(engine string) string {
	switch engine {
	case EnginePostgres:
		return "Postgres"
	case EngineMySQL:
		return "MySQL"
	}
	return "SQLite"
}

// TableNamer maps the name of a table of this module or a plugin, or of an
// index a plugin names itself (always starting with ObjectPrefix:
// "fs_files", "fs_acl_grants") to the name it has in the application's
// database. An index named by the convention's rule follows its table (IndexName):
// the prefix of a prefixing mapping, or the table's mapped name without
// its underscores. It must be pure and
// injective (two names never map to one), and return an identifier of
// letters, digits and "_" not starting with a digit, within the engine's
// limit (Postgres 63 bytes, MySQL 64, SQLite none; MaxObjectNameBytes fits
// every engine). New checks the names of the core's tables and ledgers
// against these rules, and Migrate (Contributions, MigrationSQL) those of
// every installed plugin (CodeInvalidArgument).
type TableNamer func(name string) string

// objectNamePattern finds the names a TableNamer maps in rendered SQL:
// whole words starting with ObjectPrefix, quoted or not. The rendered SQL
// of a query carries values as placeholders, never inline, so the only
// such words are object names.
var objectNamePattern = regexp.MustCompile(`\b` + ObjectPrefix + `[A-Za-z0-9_]*`)

// identifierPattern is what a mapped name must be.
var identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// tablePrefixPattern is what WithTablePrefix accepts.
var tablePrefixPattern = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// ddlStatementName names the prepared statement and session variable the
// MySQL migration guards use (see guarded): it starts with ObjectPrefix
// but is not an object, so no mapping renames it.
const ddlStatementName = ObjectPrefix + "ddl"

// WithTableNames gives every table and index of the module and its
// plugins the name fn maps it to: two Stores in one database (one per
// product, or a test beside a live one), a house naming rule
// ("storage_files"), or a database whose fs_ names are taken. Queries,
// the declared tables and the numbered releases' ledgers all use the
// mapped names, and every owner in the migration ledger ends in "@" and
// the mapped name of fs_files (Store.OwnerName); without it the names
// are the defaults, unchanged.
//
// Why a mapping applied to rendered SQL rather than to the typed table
// values: the typed columns (FileID, acl.Subject) are package values that
// carry their table, shared by every Store in the process, so a per-Store
// name can only be applied where a Store renders a statement. Every
// statement the module runs passes Store.Build, Exec, One or Each, and
// every declared table passes Store.Declare, which builds it on the
// mapped table, so the mapping reaches them all, plugins' included. SQL an application writes itself against these
// tables names them with Store.TableName.
//
// Pick the names before the first Migrate and keep them: the tables are
// not renamed for an existing database. A nil fn is CodeInvalidArgument.
func WithTableNames(fn TableNamer) Option {
	return func(s *Store) error {
		if fn == nil {
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "records: nil table namer")
		}
		s.names = fn
		return nil
	}
}

// WithTablePrefix is WithTableNames putting prefix before every name:
// WithTablePrefix("app_") makes fs_files app_fs_files and every index
// app_<type>_<columns> (app_fsfile_scope_created_at_id, IndexName). prefix
// is at least one of [a-z0-9_], not starting with a
// digit (CodeInvalidArgument otherwise). Its length is limited by the
// names it makes, as any mapping's: New refuses a prefix that makes a name
// of the core's tables or ledgers longer than the engine keeps, and
// Migrate one that does so to a plugin's, naming that name
// (CodeInvalidArgument). Up to MaxTablePrefixBytes fits every plugin on
// every engine.
func WithTablePrefix(prefix string) Option {
	return func(s *Store) error {
		if !tablePrefixPattern.MatchString(prefix) {
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "records: table prefix %q must match %s", prefix, tablePrefixPattern)
		}
		return WithTableNames(func(name string) string { return prefix + name })(s)
	}
}

// TableName is the name the table or index name (a default name, such as
// TableNameFiles or acl.TableNameGrants) has in this Store's database:
// name itself unless WithTableNames maps it. Use it in SQL the
// application writes against the fs_ tables.
func (s *Store) TableName(name string) string {
	if s.names == nil || name == ddlStatementName || !strings.HasPrefix(name, ObjectPrefix) {
		return name
	}
	return s.names(name)
}

// rename applies WithTableNames to rendered SQL: every object name in it
// becomes the mapped name. Without a mapping it returns sql unchanged.
func (s *Store) rename(sql string) string {
	if s.names == nil {
		return sql
	}
	return objectNamePattern.ReplaceAllStringFunc(sql, s.TableName)
}

// checkMapped verifies, for a Store with WithTableNames, the mapping of
// every object name in names: each maps to a valid identifier within the
// engine's limit (objectNameLimit), and no two map to one. New calls it
// (through checkDeclaredNames) on the core's names and Contributions on
// every name the owners declare, with the legacy ledgers the Store reads,
// so a bad TableNamer fails before any table is created. names are already
// mapped where they start with something else than ObjectPrefix (a
// declared table under the Store's names); those are checked as they are.
func (s *Store) checkMapped(names []string) error {
	engine := s.Engine()
	limit := objectNameLimit(engine)
	seen := map[string]bool{}
	for _, to := range names {
		if strings.HasPrefix(to, ObjectPrefix) && s.TableName(to) != to {
			to = s.TableName(to)
		}
		if !identifierPattern.MatchString(to) {
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "records: table name %q is not an identifier of letters, digits and _ (WithTablePrefix, WithTableNames)", to)
		}
		if limit > 0 && len(to) > limit {
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "records: table or index name %q is %d bytes, more than the %d %s keeps (WithTablePrefix, WithTableNames)", to, len(to), limit, engineTitle(engine))
		}
		if seen[to] {
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "records: two table names map to %q (WithTablePrefix, WithTableNames)", to)
		}
		seen[to] = true
	}
	return nil
}

// Build renders st with the Store's table names (WithTableNames): what
// Exec, One and Each run. A plugin that runs a statement any other way
// (a locking read with its own clause) builds it here, so its SQL names
// the same tables.
func (s *Store) Build(st Statement) (sqlb.Query, error) {
	q, err := st.Build()
	if err != nil {
		return sqlb.Query{}, err
	}
	q.SQL = s.rename(q.SQL)
	return q, nil
}
