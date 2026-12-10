package sqlblob

import (
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate"
	"github.com/ubgo/sqlb/ddl"
	"github.com/ubgo/sqlb/mysql"
	"github.com/ubgo/sqlb/pg"
	"github.com/ubgo/sqlb/sqlite"
)

// table is the driver's table, filesystem_blobs unless Config.Table (and
// Config.Schema) name another, as its engine creates it: the CREATE TABLE
// auto mode compares with the database (Contribution). One row is one
// stored object: its key, its bytes and the attributes Stat reports. Every
// column is NOT NULL, with no default. The key is the primary key and
// holds MaxKeyLength (1024) bytes, compared byte by byte (typesFor). It
// says IF NOT EXISTS, as every release wrote it.
func (d *Driver) table() migrate.Table {
	cols, types := d.cols, typesFor(d.engine)
	columns := []ddl.ColumnSpec{
		column(cols.key, types.key),
		column(cols.data, types.blob),
		column(cols.size, types.integer),
		column(cols.sha256, types.text),
		column(cols.contentType, types.text),
		column(cols.visibility, types.text),
		column(cols.metadata, types.text),
		column(cols.cacheControl, types.text),
		column(cols.contentDisposition, types.text),
		column(cols.contentEncoding, types.text),
		column(cols.modified, types.integer),
	}
	switch d.engine {
	case sqlb.DialectPostgres:
		// The key's "C" collation is a clause of its own, so the
		// declaration states the collation and the type apart, as the
		// catalogue reports them.
		return pg.CreateTable(cols.table).IfNotExists().Column(columns[0], columns[1:]...).
			Clause(pg.ColumnCollate(cols.key, postgresKeyCollation), pg.PrimaryKey(cols.key))
	case sqlb.DialectMySQL:
		return mysql.CreateTable(cols.table).IfNotExists().Column(columns[0], columns[1:]...).
			Clause(mysql.PrimaryKey(cols.key), mysql.InnoDB(), mysql.DefaultCharset(mysqlCharset), mysql.TableCollate(mysqlCollation))
	}
	return sqlite.CreateTable(cols.table).IfNotExists().Column(columns[0], columns[1:]...).Clause(sqlite.PrimaryKey(cols.key))
}
