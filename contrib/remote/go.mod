// Module remote caches media from other servers: link-preview images,
// an HMAC-signed image proxy and a federated media cache. A separate
// module so the core never grows an HTML parser.
module github.com/ubgo/filesystem/contrib/remote

go 1.26.0

require (
	github.com/ubgo/filesystem v0.1.0
	golang.org/x/net v0.59.0
)
