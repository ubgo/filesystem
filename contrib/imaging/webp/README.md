# github.com/ubgo/filesystem/contrib/imaging/webp

Adds WebP output, and a WebP decoder that also reads animated files (first frame) and EXIF-rotated photos, to an `imaging.Pipeline`. Its codec is the pure-Go code of `github.com/gen2brain/webp` (libwebp compiled to WebAssembly and translated to Go), copied into the module without the part that loads a system libwebp: no cgo, no system library, the same bytes on every machine, and a `CGO_ENABLED=0` program stays statically linked, so it runs on Alpine and in a scratch image. The guide is [Image processing](../../../docs/plugins/image-processing.md#codec-modules-webp-avif-heic).

## Install

```sh
go get github.com/ubgo/filesystem/contrib/imaging/webp
```

It is its own module, so an application that does not use it never downloads its dependency. Its production code may import only the standard library, `contrib/imaging` and its copy of the codec, and the codec only the standard library, which `deps_test.go` checks. `static_test.go` checks that no build of it imports `github.com/ebitengine/purego` or `github.com/gen2brain/webp`, and that a `CGO_ENABLED=0` Linux build of a program using it has no program interpreter and needs no shared library.

## Wire it

<!-- ds:block id=webppipeline-yw2vxhuh -->
**webpPipeline** · [`contrib/imaging/webp/example_test.go:18-20`](example_test.go#L18-L20)

```go
func webpPipeline() *imaging.Pipeline {
	return imaging.NewPipeline(imaging.WithEncoder(webp.Encoder()), imaging.WithDecoder(webp.Decoder()))
}
```
<!-- /ds:block hash=c8af80 -->

## Go API

| Symbol | What it is |
|---|---|
| `Encoder(opts ...Options) imaging.Encoder` | the encoder for `imaging.WithEncoder`: `FormatWebP` at the Transform quality; `Options.Lossless` writes lossless WebP (for screenshots and drawings), `Options.Method` is the speed/size trade-off 0 to 6 (0 means `DefaultMethod`, 4) |
| `imaging.TunedEncoder` (on the encoder) | a transform's `Lossless` adds to `Options.Lossless`, and its `Effort` (1 to 10) replaces `Method`, scaled onto 0 to 6 |
| `Decoder() imaging.Decoder` | the decoder for `imaging.WithDecoder`; it replaces the built-in `golang.org/x/image/webp`, adding animated files (first frame) and the EXIF orientation |
| `Native() bool` | always `false` since v0.1.3: no system libwebp is ever loaded; kept so that programs which check it keep building |

## Limits

- No system library: up to v0.1.2 the module imported `github.com/gen2brain/webp`, which loads a system libwebp at program start when one is installed (so output bytes could differ between machines) and links `github.com/ebitengine/purego`, which makes even a `CGO_ENABLED=0` Linux program dynamically linked: such a program exits with `exec ...: no such file or directory` (status 255) on Alpine and in a scratch image. Only `-tags nodynamic` avoided it, and a module cannot set build tags for its users. Since v0.1.3 the module carries the code that tag selects (`internal/codec`), so a plain `go build` or `go install` gives the same output as `-tags nodynamic` did, byte for byte (`golden_test.go`), and the tag changes nothing.
- Updating the codec: `internal/scripts/webp-vendor.sh <version>` from the repository root copies a release of `github.com/gen2brain/webp` into `internal/codec`, leaves out its loader, and records the release and commit in `internal/codec/upstream.go`; the copied files are never edited by hand. The package documentation of `internal/codec` lists the steps after it. The copy is under the MIT licence of `gen2brain/webp` and libwebp's BSD licence, both kept in `internal/codec` and named in the repository's `NOTICE`.
- Importing the module registers its format with the standard `image` package (`image.Decode`).
- Lossy output subsamples colour: flat colours come back within a few levels. The tests check decoded pixels against the source within that tolerance, and lossless output exactly.
