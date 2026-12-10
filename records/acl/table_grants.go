package acl

import "github.com/ubgo/filesystem/records"

// grantsType is fs_acl_grants' entgo.io/ent type, which names its indexes
// (records.IndexName).
const grantsType = "FsAclGrant"

// grantsTable is fs_acl_grants: one row is one grant of a level (or a deny,
// by its effect) to a subject on one resource (a file, a folder or a
// scope), until it expires. Every column is NOT NULL unless it says NULL.
// The shape is the one numbered migrations 0001 to 0003 left, and under
// WithLevelsPerSubject (perLevel) the one 0004 left.
func grantsTable(types records.SQLTypes, perLevel bool) records.Table {
	// A subject holds one grant per resource; under WithLevelsPerSubject one
	// per resource and level (migration 0004, whose key also holds the
	// level). Grants of a resource are read by its leading columns.
	resourceKey := records.Index{Was: indexResource, Unique: true, Columns: []records.IndexColumn{
		records.Key(Scope),
		records.Key(Kind),
		records.Key(Resource),
		records.Key(Subject),
	}}
	if perLevel {
		resourceKey = records.Index{Was: indexResourceLevel, Unique: true, Columns: []records.IndexColumn{
			records.Key(Scope),
			records.Key(Kind),
			records.Key(Resource),
			records.Key(Subject),
			records.Key(LevelCol),
		}}
	}
	return records.Table{
		Table: Table,
		Type:  grantsType,
		Columns: []records.ColumnSpec{
			records.Column(ID, types.Key),
			records.Column(Scope, types.Key),
			records.Column(Subject, types.Key),
			records.Column(Kind, types.Short),
			records.Column(Resource, types.Key),
			records.Column(LevelCol, types.Short),
			records.Column(CreatedAt, types.Timestamp),
			records.Column(ExpiresAt, types.Timestamp), // NULL: a grant that never expires
			records.Column(EffectCol, types.Short).Default(Allow),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			resourceKey,
			// A subject's grants in a scope (what can this subject reach).
			{Was: "fs_acl_grants_subject", Columns: []records.IndexColumn{records.Key(Scope), records.Key(Subject)}},
		},
	}
}
