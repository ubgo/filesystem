package webhooks

import "github.com/ubgo/filesystem/records"

// endpointsTable is fs_webhook_endpoints: one row is one registered
// endpoint of a scope (or a global one, for every scope): its URL, its
// signing secrets and the event kinds it takes. Every column is NOT NULL;
// a default is written on its line. The shape is the one numbered
// migrations 0001 and 0002 left.
func endpointsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: EndpointTable,
		Type:  "FsWebhookEndpoint",
		Columns: []records.ColumnSpec{
			records.Column(EndpointID, types.Key),
			records.Column(EndpointScope, types.Key),
			records.Column(EndpointURL, types.Long),
			records.Column(EndpointSecret, types.Doc),
			records.Column(EndpointKinds, types.Doc),
			records.Column(EndpointCreatedAt, types.Timestamp),
			records.Column(EndpointGlobal, types.Int).Default(endpointScoped),
		},
		PrimaryKey: []records.IndexColumn{records.Key(EndpointID)},
		Indexes: []records.Index{
			// A scope's endpoints (Endpoints, and every event's fan-out).
			{Was: "fs_webhook_endpoints_scope", Columns: []records.IndexColumn{records.Key(EndpointScope)}},
		},
	}
}
