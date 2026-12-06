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
	// Name is unique in the database (Postgres and SQLite share one index
	// namespace per schema), so prefix it with the table's name. It starts
	// with ObjectPrefix, so WithTableNames maps it with the table.
	Name    string
	Unique  bool
	Columns []IndexColumn
}

// Table declares one table in the shape this release needs: its columns,
// its primary key and its indexes. A Store turns it into the CREATE TABLE
// that migrate.Auto compares with the database (Store.Declare). Its name
// starts with ObjectPrefix, so WithTableNames maps it.
type Table struct {
	Table      sqlb.Table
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
	if len(t.Columns) == 0 {
		return nil, invalidf("records: table %s has no column", t.Table.Name)
	}
	tbl := sqlb.Table{Schema: t.Table.Schema, Name: s.TableName(t.Table.Name)}
	specs := make([]ddl.ColumnSpec, len(t.Columns))
	for i, c := range t.Columns {
		specs[i] = c.on(tbl)
	}
	pk := bindKeys(tbl, t.PrimaryKey)
	idx := make([][]boundKey, len(t.Indexes))
	for i, ix := range t.Indexes {
		if len(ix.Columns) == 0 {
			return nil, invalidf("records: index %s has no column", ix.Name)
		}
		idx[i] = bindKeys(tbl, ix.Columns)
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
			q := mysql.CreateIndex(mysql.Index{Name: s.TableName(ix.Name)}, tbl)
			if ix.Unique {
				q = q.Unique()
			}
			ct = ct.Index(q.On(els[0], els[1:]...))
		}
		return ct, nil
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
			q := pg.CreateIndex(pg.Index{Name: s.TableName(ix.Name)}, tbl).IfNotExists()
			if ix.Unique {
				q = q.Unique()
			}
			ct = ct.Index(q.On(els[0], els[1:]...))
		}
		return ct, nil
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
		q := sqlite.CreateIndex(sqlite.Index{Name: s.TableName(ix.Name)}, tbl).IfNotExists()
		if ix.Unique {
			q = q.Unique()
		}
		ct = ct.Index(q.On(els[0], els[1:]...))
	}
	return ct, nil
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
// declared for s (Declare) under owner (its base owner; the Store adds its
// instance suffix) and generation, with numbered, its frozen numbered
// migrations for s's engine (nil for a plugin that never had any). A
// plugin adds Statements to the result for data work of its own.
func (s *Store) Contribute(owner string, generation int, numbered []Migration, tables ...Table) (Contribution, error) {
	ts, err := s.DeclareAll(tables...)
	if err != nil {
		return Contribution{}, err
	}
	return Contribution{
		Contribution: migrate.Contribution{Owner: owner, Generation: generation, Tables: ts},
		Numbered:     numbered,
	}, nil
}
