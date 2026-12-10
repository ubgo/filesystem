package quota

import "github.com/ubgo/filesystem/records"

// reservationTable is fs_quota_reservations: one row is one open
// reservation, bytes of a scope held for an upload in flight (a presigned
// PUT, a tus upload) until its file is recorded, it is released, or it
// expires. Every column is NOT NULL. The shape is the one numbered
// migration 0003 created.
func reservationTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: ReservationTable,
		Type:  "FsQuotaReservation",
		Columns: []records.ColumnSpec{
			records.Column(ReservationID, types.Key),
			records.Column(ReservationScope, types.Key),
			records.Column(ReservationBytes, types.Int),
			records.Column(ReservationExpiresAt, types.Timestamp),
			records.Column(ReservationCreatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ReservationID)},
		Indexes: []records.Index{
			// A scope's reservations (purging the scope).
			{Was: "fs_quota_reservations_scope", Columns: []records.IndexColumn{records.Key(ReservationScope)}},
			// Sweep releases expired reservations across every scope.
			{Was: "fs_quota_reservations_expires", Columns: []records.IndexColumn{records.Key(ReservationExpiresAt)}},
		},
	}
}
