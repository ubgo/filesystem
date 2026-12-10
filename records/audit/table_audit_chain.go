package audit

import "github.com/ubgo/filesystem/records"

// chainTable is fs_audit_chains: one row per scope, its hash chain's head
// (last sequence number and hash) and its prune anchor, under a MAC so an
// edit outside the plugin is seen. Every column is NOT NULL; a default is
// written on its line. The shape is the one numbered migrations 0003 and
// 0004 left.
func chainTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: ChainTable,
		Type:  "FsAuditChain",
		Was:   "fs_audit_chain",
		Columns: []records.ColumnSpec{
			records.Column(ChainScope, types.Key),
			records.Column(ChainSeq, types.Int),
			records.Column(ChainHead, types.Key),
			records.Column(ChainAnchorSeq, types.Int),
			records.Column(ChainAnchorHash, types.Key),
			records.Column(ChainSince, types.Timestamp),
			records.Column(ChainAnchorAt, types.Timestamp),
			records.Column(ChainMAC, types.Key),
			records.Column(ChainKeyID, types.Short).Default(""),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ChainScope)},
	}
}
