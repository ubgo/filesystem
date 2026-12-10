package records

import (
	"github.com/ubgo/filesystem"
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate"
	"github.com/ubgo/sqlb/ddl"
	"github.com/ubgo/sqlb/mysql"
	"github.com/ubgo/sqlb/pg"
	"github.com/ubgo/sqlb/sqlite"
)

// SQLTypes are each engine's spellings of the types fs_ tables use, so a
// plugin declaring its own tables uses the same ones.
type SQLTypes struct {
	// Key is an ID or scope: indexed, up to 191 characters (MySQL's indexed
	// utf8mb4 width).
	Key string
	// Short is an owner type or role: indexed, up to 64 characters, so a
	// composite unique index stays under MySQL's 3072-byte limit.
	Short string
	// Text is a display string up to 255 characters.
	Text string
	// Long is up to 1024 characters (a storage key), not indexed.
	Long string
	// Int is a 64-bit integer.
	Int string
	// Timestamp is a UTC instant with microsecond precision.
	Timestamp string
	// Doc is large text such as JSON, not indexed.
	Doc string
}

// TypesFor returns the spellings for a supported engine. They are the
// spellings every release has created the tables with, so a declaration
// that uses them compares equal to a database an earlier release made.
func TypesFor(engine string) SQLTypes {
	switch engine {
	case EngineMySQL:
		return SQLTypes{Key: "VARCHAR(191)", Short: "VARCHAR(64)", Text: "VARCHAR(255)", Long: "VARCHAR(1024)", Int: "BIGINT", Timestamp: "DATETIME(6)", Doc: "MEDIUMTEXT"}
	case EngineSQLite:
		return SQLTypes{Key: "TEXT", Short: "TEXT", Text: "TEXT", Long: "TEXT", Int: "INTEGER", Timestamp: "TIMESTAMP", Doc: "TEXT"}
	}
	return SQLTypes{Key: "TEXT", Short: "TEXT", Text: "TEXT", Long: "TEXT", Int: "BIGINT", Timestamp: "TIMESTAMPTZ", Doc: "TEXT"}
}

// ColumnSpec is one column of a declared Table. Only Column makes one, so
// a table is always declared from the typed columns its queries use.
type ColumnSpec interface {
	// on is the column's definition on t, the table under the Store's
	// names (WithTableNames).
	on(t sqlb.Table) ddl.ColumnSpec
}

// ColumnDef is a column of a declared Table: the typed column the queries
// use, spelled for the engine with sqlType (from TypesFor), so a table
// cannot be declared under one name or type and read under another.
// Nullability follows the Go type: a pointer column is NULL, any other NOT
// NULL.
type ColumnDef[T any] struct {
	col     sqlb.Expr[T]
	sqlType string
	def     *T
}

// Column declares col with sqlType.
func Column[T any](col sqlb.Expr[T], sqlType string) ColumnDef[T] {
	return ColumnDef[T]{col: col, sqlType: sqlType}
}

// Default gives the column a default, which the existing rows take when a
// release adds it to a table that has rows.
func (c ColumnDef[T]) Default(v T) ColumnDef[T] {
	c.def = &v
	return c
}

func (c ColumnDef[T]) on(t sqlb.Table) ddl.ColumnSpec {
	d := ddl.Column(sqlb.Col[T](t, c.col.Name())).As(ddl.RawType[T](c.sqlType))
	if c.def != nil {
		d = d.Default(*c.def)
	}
	return d
}

// IndexColumn is one column of a primary key or an index, for every engine
// at once.
type IndexColumn struct {
	name string
	bind func(t sqlb.Table) boundKey
}

// boundKey is an IndexColumn on one table, as each engine's builders take
// it.
type boundKey struct {
	ref  ddl.ColumnRef
	pg   pg.IndexElement
	lite sqlite.IndexElement
	my   mysql.IndexElement
}

// Key makes an index column of col.
func Key[T any](col sqlb.Expr[T]) IndexColumn {
	return IndexColumn{name: col.Name(), bind: func(t sqlb.Table) boundKey {
		c := sqlb.Col[T](t, col.Name())
		return boundKey{ref: c, pg: pg.IndexKey(c), lite: sqlite.IndexKey(c), my: mysql.IndexKey(c)}
	}}
}

// KeyPrefix makes an index column of the first n characters of a text
// column on MySQL, whose index keys are capped at 3072 bytes (a Long
// column is 4096 bytes in utf8mb4), and of the whole column on Postgres
// and SQLite, which have no such cap. Lookups by the full value still use
// the index; MySQL rechecks the rest of the value on the rows it finds.
func KeyPrefix[T ~string](col sqlb.Expr[T], n int) IndexColumn {
	return IndexColumn{name: col.Name(), bind: func(t sqlb.Table) boundKey {
		c := sqlb.Col[T](t, col.Name())
		return boundKey{ref: c, pg: pg.IndexKey(c), lite: sqlite.IndexKey(c), my: mysql.IndexPrefix(c, n)}
	}}
}

// Index describes a non-primary index of a table.
type Index struct {
	// Name is the index's name, or empty for the convention's name
	// (IndexName: the table's Type in lower case and the columns), which
	// the Store maps with the table; empty needs the table's Type. A name
	// given here is unique in the database (Postgres and SQLite share one
	// index namespace per schema), so it starts with the table's name, and
	// with ObjectPrefix, so WithTableNames maps it with the table.
	Name    string
	Unique  bool
	Columns []IndexColumn
	// Was is the index's default name in an earlier release (before the naming convention
	// naming), or empty for one that never had another. Migrate renames an
	// index of that name, under the Store's mapping, to this one in place
	// (a contrib/migrate rename hint), so a database the earlier release
	// made keeps it without a rebuild; on a database without it the hint
	// does nothing.
	Was string
}

// Table declares one table in the shape this release needs: its columns,
// its primary key and its indexes. A Store turns it into the CREATE TABLE
// that migrate.Auto compares with the database (Store.Declare). Its name
// starts with ObjectPrefix, so WithTableNames maps it.
type Table struct {
	Table sqlb.Table
	// Type is the table's type name (FsFile for fs_files): an
	// index that names none takes the convention's name for an index of that type
	// (IndexName). Empty for a table whose indexes all have a Name.
	Type string
	// Was is the table's default name in an earlier release (fs_audits for
	// fs_audits), or empty for one that never had another. Migrate renames
	// a table of that name, under the Store's mapping, to this one in place,
	// rows and all (a contrib/migrate rename hint), before it compares
	// anything else; on a database without it the hint does nothing.
	Was        string
	Columns    []ColumnSpec
	PrimaryKey []IndexColumn
	Indexes    []Index
}

// MySQL table options: the byte-exact collation, so a name compares byte
// for byte as it does on Postgres and SQLite. Every release created the
// tables with them.
const (
	mysqlCharset   = "utf8mb4"
	mysqlCollation = "utf8mb4_bin"
)

// Declare is t as this Store's engine creates it, under the Store's table
// names (WithTableNames): the value a contribution lists in
// migrate.Contribution.Tables. On Postgres and SQLite the table and each
// index say IF NOT EXISTS, as every numbered release wrote them. MySQL has
// no CREATE INDEX IF NOT EXISTS, so there an index of a table that may
// already exist needs a guard no plain script can carry (MigrationSQL):
// the table and its indexes are plain CREATE statements, which auto mode
// runs only where the catalogue lacks the object, and the table is InnoDB
// with utf8mb4 and utf8mb4_bin, as every release made it. A table with no
// column, or an index with no column, is CodeInvalidArgument.
func (s *Store) Declare(t Table) (migrate.Table, error) {
	d, _, err := s.declare(t)
	return d, err
}

// declare is Declare, with the contrib/migrate rename hints that move a
// database an earlier release made to t's names in place: the table from
// its Was name, and each index from its Was name, both under the Store's
// mapping. An index of no Name takes the convention's name (IndexName), which needs
// t.Type.
func (s *Store) declare(t Table) (migrate.Table, []migrate.Rename, error) {
	if len(t.Columns) == 0 {
		return nil, nil, invalidf("records: table %s has no column", t.Table.Name)
	}
	tbl := sqlb.Table{Schema: t.Table.Schema, Name: s.TableName(t.Table.Name)}
	specs := make([]ddl.ColumnSpec, len(t.Columns))
	for i, c := range t.Columns {
		specs[i] = c.on(tbl)
	}
	pk := bindKeys(tbl, t.PrimaryKey)
	idx := make([][]boundKey, len(t.Indexes))
	names := make([]string, len(t.Indexes))
	for i, ix := range t.Indexes {
		if len(ix.Columns) == 0 {
			return nil, nil, invalidf("records: index %s of table %s has no column", ix.Name, t.Table.Name)
		}
		idx[i] = bindKeys(tbl, ix.Columns)
		switch {
		case ix.Name != "":
			names[i] = s.TableName(ix.Name)
		case t.Type == "":
			return nil, nil, invalidf("records: an index of table %s has no name and the table no Type to name it by", t.Table.Name)
		default:
			cols := make([]string, len(ix.Columns))
			for j, c := range ix.Columns {
				cols[j] = c.name
			}
			names[i] = s.IndexName(t.Table.Name, t.Type, cols...)
		}
	}
	var renames []migrate.Rename
	if t.Was != "" && s.formerName(t.Was) != tbl.Name {
		renames = append(renames, migrate.RenameTable(tbl, s.formerName(t.Was)))
	}
	// renameIndex adds the hint for index i, built as q, when it had
	// another name.
	renameIndex := func(i int, q migrate.NamedIndex) {
		if was := t.Indexes[i].Was; was != "" && s.formerName(was) != names[i] {
			renames = append(renames, migrate.RenameIndex(q, s.formerName(was)))
		}
	}
	switch engineOf(s.dialect) {
	case EngineMySQL:
		clauses := make([]mysql.TableClause, 0, 4)
		if len(pk) > 0 {
			clauses = append(clauses, mysql.PrimaryKey(pk[0].ref, refsOf(pk[1:])...))
		}
		clauses = append(clauses, mysql.InnoDB(), mysql.DefaultCharset(mysqlCharset), mysql.TableCollate(mysqlCollation))
		ct := mysql.CreateTable(tbl).Columns(specs).Clause(clauses...)
		for i, ix := range t.Indexes {
			els := make([]mysql.IndexElement, len(idx[i]))
			for j, k := range idx[i] {
				els[j] = k.my
			}
			q := mysql.CreateIndex(mysql.Index{Name: names[i]}, tbl)
			if ix.Unique {
				q = q.Unique()
			}
			built := q.On(els[0], els[1:]...)
			renameIndex(i, built)
			ct = ct.Index(built)
		}
		return ct, renames, nil
	case EnginePostgres:
		ct := pg.CreateTable(tbl).IfNotExists().Columns(specs)
		if len(pk) > 0 {
			ct = ct.Clause(pg.PrimaryKey(pk[0].ref, refsOf(pk[1:])...))
		}
		for i, ix := range t.Indexes {
			els := make([]pg.IndexElement, len(idx[i]))
			for j, k := range idx[i] {
				els[j] = k.pg
			}
			q := pg.CreateIndex(pg.Index{Name: names[i]}, tbl).IfNotExists()
			if ix.Unique {
				q = q.Unique()
			}
			built := q.On(els[0], els[1:]...)
			renameIndex(i, built)
			ct = ct.Index(built)
		}
		return ct, renames, nil
	}
	ct := sqlite.CreateTable(tbl).IfNotExists().Columns(specs)
	if len(pk) > 0 {
		ct = ct.Clause(sqlite.PrimaryKey(pk[0].ref, refsOf(pk[1:])...))
	}
	for i, ix := range t.Indexes {
		els := make([]sqlite.IndexElement, len(idx[i]))
		for j, k := range idx[i] {
			els[j] = k.lite
		}
		q := sqlite.CreateIndex(sqlite.Index{Name: names[i]}, tbl).IfNotExists()
		if ix.Unique {
			q = q.Unique()
		}
		built := q.On(els[0], els[1:]...)
		renameIndex(i, built)
		ct = ct.Index(built)
	}
	return ct, renames, nil
}

// formerName is the name an object of default name was has in a database
// an earlier release made under the Store's mapping: TableName, cut to the
// 63 bytes Postgres keeps of an identifier, as Postgres cut it silently
// when a numbered release under a long WithTablePrefix created it.
func (s *Store) formerName(was string) string {
	name := s.TableName(was)
	if s.Engine() == EnginePostgres && len(name) > MaxObjectNameBytes {
		name = name[:MaxObjectNameBytes]
	}
	return name
}

// DeclareAll is Declare over every table, in order: a contribution's
// Tables.
func (s *Store) DeclareAll(ts ...Table) ([]migrate.Table, error) {
	out := make([]migrate.Table, len(ts))
	for i, t := range ts {
		d, err := s.Declare(t)
		if err != nil {
			return nil, err
		}
		out[i] = d
	}
	return out, nil
}

func bindKeys(t sqlb.Table, cols []IndexColumn) []boundKey {
	out := make([]boundKey, len(cols))
	for i, c := range cols {
		out[i] = c.bind(t)
	}
	return out
}

func refsOf(ks []boundKey) []ddl.ColumnRef {
	out := make([]ddl.ColumnRef, len(ks))
	for i, k := range ks {
		out[i] = k.ref
	}
	return out
}

// invalidf is a CodeInvalidArgument error: a declaration that cannot be
// built.
func invalidf(format string, args ...any) error {
	return filesystem.Errorf(filesystem.CodeInvalidArgument, format, args...)
}

// Contribute is the Contribution of a plugin whose tables are tables,
// declared for s (Declare), with the rename hints of every table and index
// that had another name (Table.Was, Index.Was), under owner (its base owner; the Store adds its
// instance suffix) and generation, with numbered, its frozen numbered
// migrations for s's engine (nil for a plugin that never had any). A
// plugin adds Statements to the result for data work of its own.
func (s *Store) Contribute(owner string, generation int, numbered []Migration, tables ...Table) (Contribution, error) {
	c := Contribution{
		Contribution: migrate.Contribution{Owner: owner, Generation: generation},
		Numbered:     numbered,
	}
	for _, t := range tables {
		d, renames, err := s.declare(t)
		if err != nil {
			return Contribution{}, err
		}
		c.Tables = append(c.Tables, d)
		c.Renames = append(c.Renames, renames...)
	}
	return c, nil
}
