package videoplatform

import "github.com/ubgo/filesystem/records"

// assetsTable is fs_video_assets: one row per file published to a video
// platform, the platform's asset for it (its ID, status, playback ID, HLS
// and thumbnail URLs, duration) and when that state was reported. Every
// column is NOT NULL; a default is written on its line. The shape is the
// one numbered migrations 0001 and 0002 left.
func assetsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsVideoAsset",
		Columns: []records.ColumnSpec{
			records.Column(Scope, types.Key),
			records.Column(FileID, types.Key),
			records.Column(AssetPlatform, types.Short),
			records.Column(AssetID, types.Key),
			records.Column(AssetStatus, types.Short),
			records.Column(PlaybackID, types.Text),
			records.Column(HLS, types.Long),
			records.Column(Thumbnail, types.Long),
			records.Column(DurationMS, types.Int),
			records.Column(Detail, types.Text),
			records.Column(StateAt, types.Int).Default(0),
		},
		PrimaryKey: []records.IndexColumn{records.Key(Scope), records.Key(FileID)},
		Indexes: []records.Index{
			// A platform's webhook names its asset: one file per asset.
			{Was: "fs_video_assets_asset", Unique: true, Columns: []records.IndexColumn{records.Key(AssetPlatform), records.Key(AssetID)}},
		},
	}
}
