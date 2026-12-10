// Module fschi is the chi adapter. A separate module so chi reaches only the
// applications that use it.
module github.com/ubgo/filesystem/contrib/chi

go 1.26.0

require (
	github.com/go-chi/chi/v5 v5.2.5
	github.com/ubgo/filesystem v0.1.0
	github.com/ubgo/filesystem/contrib/internal/fwtest v0.1.3
	github.com/ubgo/filesystem/records v0.1.12
)

require (
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.0.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/ubgo/sqlb v0.1.11 // indirect
	github.com/ubgo/sqlb/contrib/migrate v0.1.25 // indirect
	golang.org/x/sys v0.48.0 // indirect
	modernc.org/libc v1.77.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.60.1 // indirect
)
