package records

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Names as entgo.io/ent generates them. Every table the module and its
// bundled plugins declare is named the way ent names the table of a type,
// and every index the way ent names an index of it, so an application that
// later reads or moves these tables with ent keeps the database it has. A
// table's type is the words of its name, singular, each capitalised
// (fs_files is FsFile, fs_audits FsAudit), and:
//
//   - the table is snake_case of the plural of the type, through the inflect
//     rules ent uses (entc/gen Type.Table): fs_files, fs_audits,
//     fs_egress_dailies, fs_quota_usages;
//   - an index, unique or not, is the type in lower case and its columns,
//     joined by "_" (entc/gen Type.addIndexes): fsfile_scope_created_at_id.
//
// A Table with Type set takes these names for every Index that names
// none (IndexName); a Table without Type, a third-party plugin's written
// before, keeps the names its Index values give.
//
// Under WithTablePrefix the prefix starts every index name too
// (app_fsfile_scope_created_at_id), because Postgres keeps index names per
// schema and two prefixed Stores in one schema must not share one; under
// another WithTableNames mapping an index name starts with its table's
// mapped name without its underscores, as ent names the index of a type
// whose table that is. A name longer than MaxObjectNameBytes, which only a
// mapping makes, keeps its first bytes and ends in a hash of the whole
// name (shortName), so every prefix records ever accepted still fits.

// IndexName is the name the index over cols (column names, in key order)
// of table (its default name, such as TableNameFiles) of ent type typ
// (FsFile) has under names, the Store's mapping (nil for the default
// names): typ in lower case, then the columns, joined by "_", under the
// mapping as described above. contrib/ent names a mirrored index with it,
// and Store.IndexName is this under the Store's own mapping.
func IndexName(names TableNamer, table, typ string, cols ...string) string {
	return shortName(indexBase(names, table, typ) + "_" + strings.Join(cols, "_"))
}

// IndexName is the name the index over cols of table (its default name) of
// ent type typ has in this Store's database (see the package-level
// IndexName): SQL an application writes against an index of these tables
// (a hint, a DROP for a migration of its own) names it with this.
func (s *Store) IndexName(table, typ string, cols ...string) string {
	return IndexName(s.names, table, typ, cols...)
}

// indexBase is the first part of every index name of table of type typ
// under names: the type in lower case, after the prefix a prefixing
// mapping puts before table, or, under any other mapping, table's mapped
// name without its underscores.
func indexBase(names TableNamer, table, typ string) string {
	base := strings.ToLower(typ)
	if names == nil {
		return base
	}
	mapped := names(table)
	if prefix, ok := strings.CutSuffix(mapped, table); ok {
		return prefix + base
	}
	return strings.ReplaceAll(mapped, "_", "")
}

// shortNameHash is how many hex digits of the name's SHA-256 end a
// shortened name.
const shortNameHash = 8

// shortName is name when it fits MaxObjectNameBytes, else its first bytes,
// "_" and the first shortNameHash hex digits of its SHA-256, MaxObjectNameBytes
// in all: deterministic, so every start names the index alike, and
// distinct for two long names that share their first bytes. Names are ASCII
// identifiers, so a byte cut is a character cut.
func shortName(name string) string {
	if len(name) <= MaxObjectNameBytes {
		return name
	}
	sum := sha256.Sum256([]byte(name))
	return name[:MaxObjectNameBytes-shortNameHash-1] + "_" + hex.EncodeToString(sum[:])[:shortNameHash]
}
