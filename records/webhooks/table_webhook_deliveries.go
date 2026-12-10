package webhooks

import "github.com/ubgo/filesystem/records"

// deliveriesTable is fs_webhook_deliveries: one row is one event to deliver
// to one endpoint: its payload and headers, its state, attempts, next try
// and last error. Every column is NOT NULL; a default is written on its
// line. The shape is the one numbered migrations 0001 and 0003 left.
func deliveriesTable(types records.SQLTypes, engine string) records.Table {
	// headers is NOT NULL DEFAULT '', except on MySQL, which gives a TEXT
	// column no literal default, so there it has none (0003 added it
	// nullable, filled it with "" and made it NOT NULL); every delivery
	// holds "" or its headers.
	headers := records.Column(DeliveryHeaders, types.Doc).Default("")
	if engine == records.EngineMySQL {
		headers = records.Column(DeliveryHeaders, types.Doc)
	}
	return records.Table{
		Table: DeliveryTable,
		Type:  "FsWebhookDelivery",
		Columns: []records.ColumnSpec{
			records.Column(DeliveryID, types.Key),
			records.Column(DeliveryEndpointID, types.Key),
			records.Column(DeliveryScope, types.Key),
			records.Column(DeliveryEventID, types.Key),
			records.Column(DeliveryKind, types.Short),
			records.Column(DeliveryPayload, types.Doc),
			records.Column(DeliveryState, types.Short),
			records.Column(DeliveryAttempts, types.Int),
			records.Column(DeliveryNextAt, types.Timestamp),
			records.Column(DeliveryLastError, types.Text),
			records.Column(DeliveryCreatedAt, types.Timestamp),
			records.Column(DeliveryUpdatedAt, types.Timestamp),
			headers, // Doc, DEFAULT '' (none on MySQL), see above
		},
		PrimaryKey: []records.IndexColumn{records.Key(DeliveryID)},
		Indexes: []records.Index{
			// Deliver picks the pending deliveries that are due; Prune
			// reads the delivered and failed ones.
			{Was: "fs_webhook_deliveries_due", Columns: []records.IndexColumn{records.Key(DeliveryState), records.Key(DeliveryNextAt)}},
			// An endpoint's deliveries, oldest first. No query of this
			// release filters by endpoint; kept as migration 0001 made it.
			{Was: "fs_webhook_deliveries_endpoint", Columns: []records.IndexColumn{records.Key(DeliveryEndpointID), records.Key(DeliveryCreatedAt)}},
		},
	}
}
