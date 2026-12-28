// Package codec is the pure-Go WebP codec of github.com/gen2brain/webp
// (MIT, LICENSE here): libwebp (BSD, LICENSE.libwebp here) compiled to
// WebAssembly and translated to Go by wasm2go, with the Go code around it.
// It is the code that upstream builds under -tags nodynamic, copied without
// the part that loads a system libwebp through github.com/ebitengine/purego.
//
// Why a copy: purego makes every program that links it a dynamically
// linked one on Linux, CGO_ENABLED=0 included, so a program importing
// gen2brain/webp does not start on Alpine or in a scratch image, and only
// the nodynamic build tag avoids it. A module cannot set build tags for its
// dependencies, so a plain go install of an application could not get a
// static binary. This package never imports purego; contrib/imaging/webp's
// guard tests check that, and that a CGO_ENABLED=0 Linux build has no
// program interpreter.
//
// Every file except this one and the tests is written by
// internal/scripts/webp-vendor.sh; upstream.go records the release and
// commit. To update, from the repository root:
//
//	internal/scripts/webp-vendor.sh v0.6.5
//
// then review the diff, run the module's tests (TestGolden pins the output
// bytes and says how to record new ones when libwebp changes on purpose),
// and add a CHANGELOG entry. Never edit the copied files by hand.
package codec
