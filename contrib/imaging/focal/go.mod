// Module focal keeps a focal point per image in the variants table, so
// variants are cropped around it.
//
// It is its own module since contrib/imaging v0.1.7, so an application
// that only resizes or encodes images does not inherit records, sqlb or a
// SQL driver. It requires contrib/imaging v0.1.7 or later: earlier
// versions held this package themselves, which would be an ambiguous import.
module github.com/ubgo/filesystem/contrib/imaging/focal

go 1.26.0

require (
	github.com/ubgo/filesystem v0.1.0
	github.com/ubgo/filesystem/contrib/imaging v0.1.7
	github.com/ubgo/filesystem/contrib/imaging/variants v0.1.0
	github.com/ubgo/filesystem/records v0.1.12
	github.com/ubgo/sqlb v0.1.11
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/go-sql-driver/mysql v1.10.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.7.5 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.0.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/ubgo/sqlb/contrib/migrate v0.1.25 // indirect
	golang.org/x/crypto v0.37.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/sync v0.23.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	modernc.org/libc v1.77.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.60.1 // indirect
)
