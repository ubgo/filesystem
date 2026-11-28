// Module crypt encrypts objects before they reach a backend. A separate
// module so the core never carries key handling, and so an application
// that does not encrypt never compiles it.
module github.com/ubgo/filesystem/contrib/crypt

go 1.26.0

require github.com/ubgo/filesystem v0.1.0
