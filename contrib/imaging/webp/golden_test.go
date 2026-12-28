package webp_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/draw"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ubgo/filesystem/contrib/imaging"
	"github.com/ubgo/filesystem/contrib/imaging/webp"
)

// golden holds the SHA-256 of every output goldenOutputs makes, recorded
// from contrib/imaging/webp v0.1.2 built with -tags nodynamic (the
// compiled-in code of github.com/gen2brain/webp v0.6.4, before the codec
// was copied into internal/codec). The copy must give the same bytes.
// When libwebp changes on purpose (internal/scripts/webp-vendor.sh with a
// new release), run the test, check the new images by eye, and paste the
// lines it prints.
var golden = map[string]string{
	"bounds/anim.webp":                 "500x360",
	"bounds/exif.webp":                 "256x512",
	"config/anim.webp":                 "500x360",
	"config/exif.webp":                 "512x256",
	"decode/anim.webp":                 "ab0a21537f3f7d4799e2001c257215c036a55b172394f73b351d33dfa9ed8b2b",
	"decode/exif.webp":                 "90ea93aebf26ae73aa16e1bff8d77e9105641ab1069d8b05a61937710f5a2baf",
	"encode/noise/lossless/q100":       "584b1ba3ec362b59cd977ca3a4d1ac6bd2335fcf279121fd3225f5a72b7a5965",
	"encode/noise/lossless/q5":         "584b1ba3ec362b59cd977ca3a4d1ac6bd2335fcf279121fd3225f5a72b7a5965",
	"encode/noise/lossless/q80":        "584b1ba3ec362b59cd977ca3a4d1ac6bd2335fcf279121fd3225f5a72b7a5965",
	"encode/noise/method0/q100":        "7e6242c9f8c24c9b20110c7eaec36551ea3450d0f7105263db940ca28e4fcb56",
	"encode/noise/method0/q5":          "ea61109943413d72e6742d4c7741215d888dd736e9d8574637da79a3dc69c9d3",
	"encode/noise/method0/q80":         "ba2cb1bd63a57ac3e56b5081bc6a8a2141b110bab5e52173f7927c74015150f0",
	"encode/noise/method6/q100":        "38a6486c9afe0a0adc484dc2e64e07a22543c4ff4bd1465891342a6ef79a5fa4",
	"encode/noise/method6/q5":          "541aab3652155449535e9adf221267579a74fd8a690e81086f7090f48e383e88",
	"encode/noise/method6/q80":         "e3d42305a5d75891a2a703fe6f281dea35b6deeb054f12a201397a0e97e530f4",
	"encode/noise/q80/q100":            "7e6242c9f8c24c9b20110c7eaec36551ea3450d0f7105263db940ca28e4fcb56",
	"encode/noise/q80/q5":              "ea61109943413d72e6742d4c7741215d888dd736e9d8574637da79a3dc69c9d3",
	"encode/noise/q80/q80":             "ba2cb1bd63a57ac3e56b5081bc6a8a2141b110bab5e52173f7927c74015150f0",
	"encode/opaque/lossless/q100":      "7c157a8ab371d5ab14c3c28d80a012696c782b2c872015b279e4d40457a4d260",
	"encode/opaque/lossless/q5":        "7c157a8ab371d5ab14c3c28d80a012696c782b2c872015b279e4d40457a4d260",
	"encode/opaque/lossless/q80":       "7c157a8ab371d5ab14c3c28d80a012696c782b2c872015b279e4d40457a4d260",
	"encode/opaque/method0/q100":       "cb7e75bd0682cfda26d90ad67076a39a275176dfd227891ffa43048618037c11",
	"encode/opaque/method0/q5":         "2e199a982af01feb4ee3154a92e0a89c130c8f297a22e5a5ea49d4b7240c0bdd",
	"encode/opaque/method0/q80":        "5a2d51bfcc798fa935997feef0a9257dcb410e6c74cc0e1d5351eabca2d2a3cc",
	"encode/opaque/method6/q100":       "cb7e75bd0682cfda26d90ad67076a39a275176dfd227891ffa43048618037c11",
	"encode/opaque/method6/q5":         "2e199a982af01feb4ee3154a92e0a89c130c8f297a22e5a5ea49d4b7240c0bdd",
	"encode/opaque/method6/q80":        "5a2d51bfcc798fa935997feef0a9257dcb410e6c74cc0e1d5351eabca2d2a3cc",
	"encode/opaque/q80/q100":           "cb7e75bd0682cfda26d90ad67076a39a275176dfd227891ffa43048618037c11",
	"encode/opaque/q80/q5":             "2e199a982af01feb4ee3154a92e0a89c130c8f297a22e5a5ea49d4b7240c0bdd",
	"encode/opaque/q80/q80":            "5a2d51bfcc798fa935997feef0a9257dcb410e6c74cc0e1d5351eabca2d2a3cc",
	"encode/transparent/lossless/q100": "5ac4bf9737d666765d97455a9ba4bf8c7aa53ace99dcc0963179cb91d638f9de",
	"encode/transparent/lossless/q5":   "bee18155e9ff239b6b35b0c409b301943f51eb230d2f4e42c1a92ff3b58ab35c",
	"encode/transparent/lossless/q80":  "5ac4bf9737d666765d97455a9ba4bf8c7aa53ace99dcc0963179cb91d638f9de",
	"encode/transparent/method0/q100":  "c0e3eb89a6dfe9c438cf44932ba816c2db46aa6cfa5d7e1f7bc5c9709e73bdcf",
	"encode/transparent/method0/q5":    "54d5fa8a40e8b3338b9ad29a911c606232cf0ae70ded590058c6b0ec407a815b",
	"encode/transparent/method0/q80":   "a51eb847f9d4c19df245d608584f4fb178b9af8971b3432290f1f14b4d410bcc",
	"encode/transparent/method6/q100":  "b959b8f725c3d5f3a85e55f6c519ccf20fd73ad1733f162089bf4d2a49ca0291",
	"encode/transparent/method6/q5":    "66ce5c485a2e606f7cc2926959740a39354beab57f421c069aa89246b79ebaae",
	"encode/transparent/method6/q80":   "d0ef5eb14dcc507525d11ddc63878e12e00c14890e1f98dedcf4a5ada0bcf8d9",
	"encode/transparent/q80/q100":      "c0e3eb89a6dfe9c438cf44932ba816c2db46aa6cfa5d7e1f7bc5c9709e73bdcf",
	"encode/transparent/q80/q5":        "54d5fa8a40e8b3338b9ad29a911c606232cf0ae70ded590058c6b0ec407a815b",
	"encode/transparent/q80/q80":       "a51eb847f9d4c19df245d608584f4fb178b9af8971b3432290f1f14b4d410bcc",
	"tuned/noise/q0-e5-ltrue":          "584b1ba3ec362b59cd977ca3a4d1ac6bd2335fcf279121fd3225f5a72b7a5965",
	"tuned/noise/q70-e10-lfalse":       "365ad12e400705074a25cfea8103a46afe42757d5d97cd52f80bea6742bd9aec",
	"tuned/noise/q70-e1-lfalse":        "579f62ff0cdc63076a6a1a5073ae53a4bd313c6596bd98802cddd3c98fc57a27",
	"tuned/opaque/q0-e5-ltrue":         "7c157a8ab371d5ab14c3c28d80a012696c782b2c872015b279e4d40457a4d260",
	"tuned/opaque/q70-e10-lfalse":      "80994ad3a9bef4a3f545bddcf4fda969aa7b81a1c454365761fbb1b9008de31d",
	"tuned/opaque/q70-e1-lfalse":       "d74432f2dd31f374cf2f4a6ce2e028d15ba03e1cd41b51b724853f009db3dae7",
	"tuned/transparent/q0-e5-ltrue":    "d9b7f3580a22cb9220cc7671b9f5640052a70b7c2e5e5f531b69255bf82f1dd1",
	"tuned/transparent/q70-e10-lfalse": "2d9107dd791b4bfb8ea5929c348fd851eaaa43bd73ad67ed7ef47446509b9904",
	"tuned/transparent/q70-e1-lfalse":  "793ab6dc5d467c58ee093998880a35992690d31aabe4f67574380338140d525e",
}

// transparent is a 48 × 32 gradient whose alpha runs from 0 to 255, so
// lossy and lossless output both carry an alpha plane.
func transparent() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 48, 32))
	for y := range 32 {
		for x := range 48 {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = uint8(x*5), uint8(y*8), 128, uint8(x*255/47)
		}
	}
	return img
}

// pixels hashes an image's bounds and its pixels as NRGBA.
func pixels(img image.Image) string {
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	sum := sha256.Sum256(append([]byte(fmt.Sprintf("%dx%d:", b.Dx(), b.Dy())), dst.Pix...))
	return hex.EncodeToString(sum[:])
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// goldenOutputs encodes opaque and transparent images with every setting
// the module offers and decodes animated and EXIF-rotated files, through
// the public API only, and returns a digest of each output.
func goldenOutputs(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	sources := map[string]image.Image{"opaque": pattern(), "noise": noise(), "transparent": transparent()}
	encoders := map[string]imaging.Encoder{
		"q80":      webp.Encoder(),
		"lossless": webp.Encoder(webp.Options{Lossless: true}),
		"method0":  webp.Encoder(webp.Options{Method: 0}),
		"method6":  webp.Encoder(webp.Options{Method: 6}),
	}
	for sn, src := range sources {
		for en, enc := range encoders {
			for _, q := range []int{5, 80, 100} {
				var b bytes.Buffer
				if err := enc.Encode(&b, src, q); err != nil {
					t.Fatalf("%s %s q%d: %v", sn, en, q, err)
				}
				out[fmt.Sprintf("encode/%s/%s/q%d", sn, en, q)] = digest(b.Bytes())
			}
		}
		tuned, ok := webp.Encoder().(imaging.TunedEncoder)
		if !ok {
			t.Fatal("the encoder is not an imaging.TunedEncoder")
		}
		for _, s := range []imaging.EncodeSettings{{Quality: 70, Effort: 1}, {Quality: 70, Effort: imaging.MaxEffort}, {Lossless: true, Effort: 5}} {
			var b bytes.Buffer
			if err := tuned.EncodeTuned(&b, src, s); err != nil {
				t.Fatalf("%s tuned %+v: %v", sn, s, err)
			}
			out[fmt.Sprintf("tuned/%s/q%d-e%d-l%t", sn, s.Quality, s.Effort, s.Lossless)] = digest(b.Bytes())
		}
	}
	dec := webp.Decoder()
	for _, f := range []string{"anim.webp", "exif.webp"} {
		data, err := os.ReadFile("testdata/" + f)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := dec.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s config: %v", f, err)
		}
		out["config/"+f] = fmt.Sprintf("%dx%d", cfg.Width, cfg.Height)
		img, err := dec.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out["decode/"+f] = pixels(img)
		out["bounds/"+f] = fmt.Sprintf("%dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}
	return out
}

// TestGolden pins the codec's output bytes, encoded and decoded, to those
// of the build it replaced.
func TestGolden(t *testing.T) {
	got := goldenOutputs(t)
	var lines []string
	for k, v := range got {
		lines = append(lines, fmt.Sprintf("\t%q: %q,", k, v))
		if golden[k] != v {
			t.Errorf("%s: got %s, recorded %s", k, v, golden[k])
		}
	}
	for k := range golden {
		if _, ok := got[k]; !ok {
			t.Errorf("%s: recorded but no longer made", k)
		}
	}
	if t.Failed() {
		slices.Sort(lines)
		t.Logf("outputs of this build:\n%s", strings.Join(lines, "\n"))
	}
}
