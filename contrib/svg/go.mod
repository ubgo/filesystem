// Module svg sanitises user-uploaded SVG in pure Go. A separate module so
// the core's sniffing never grows an XML rewriter, and so an application
// that does not accept SVG never compiles one.
module github.com/ubgo/filesystem/contrib/svg

go 1.26.0

require github.com/ubgo/filesystem v0.1.0
