package share

import "github.com/ubgo/filesystem/records"

// eventsTable is fs_share_events: one row is one use of a share link (a
// download, or an upload through a request link) by a viewer at a time,
// for Stats. Every column is NOT NULL. The shape is the one numbered
// migration 0002 created.
func eventsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: EventsTable,
		Type:  "FsShareEvent",
		Columns: []records.ColumnSpec{
			records.Column(EventID, types.Key),
			records.Column(EventScope, types.Key),
			records.Column(EventShareID, types.Key),
			records.Column(EventAt, types.Timestamp),
			records.Column(EventViewer, types.Key),
		},
		PrimaryKey: []records.IndexColumn{records.Key(EventID)},
		Indexes: []records.Index{
			// Stats reads one link's uses, newest first, paged by (at, id).
			{Was: "fs_share_events_share", Columns: []records.IndexColumn{records.Key(EventShareID), records.Key(EventAt), records.Key(EventID)}},
		},
	}
}
