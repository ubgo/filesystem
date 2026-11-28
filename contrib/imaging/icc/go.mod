module github.com/ubgo/filesystem/contrib/imaging/icc

go 1.26.0

// Tests run the converter inside an imaging.Pipeline; the package itself
// imports only the standard library (deps_test.go).
require github.com/ubgo/filesystem/contrib/imaging v0.1.0

require (
	github.com/ubgo/filesystem v0.1.0 // indirect
	golang.org/x/image v0.46.0 // indirect
)
