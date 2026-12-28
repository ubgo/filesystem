// Command staticprobe encodes and decodes one WebP image through this
// module. static_test.go builds it with CGO_ENABLED=0 for Linux and checks
// that the binary is statically linked; run in an Alpine or scratch
// container, it prints "webp ok" and exits 0.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"os"

	"github.com/ubgo/filesystem/contrib/imaging/webp"
)

func main() {
	src := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for i := range src.Pix {
		src.Pix[i] = uint8(i)
	}
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var b bytes.Buffer
	if err := webp.Encoder().Encode(&b, src, 80); err != nil {
		fmt.Fprintln(os.Stderr, "encode:", err)
		os.Exit(1)
	}
	img, err := webp.Decoder().Decode(bytes.NewReader(b.Bytes()))
	if err != nil || img.Bounds().Dx() != 40 || img.Bounds().Dy() != 30 {
		fmt.Fprintln(os.Stderr, "decode:", err)
		os.Exit(1)
	}
	fmt.Printf("webp ok: %d bytes, native %t\n", b.Len(), webp.Native())
}
