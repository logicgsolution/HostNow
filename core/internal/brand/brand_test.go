package brand

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestBrandLimits(t *testing.T) {
	var oversized bytes.Buffer
	if err := png.Encode(&oversized, image.NewRGBA(image.Rect(0, 0, 401, 1))); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Brand){
		func(b *Brand) { b.Logo = oversized.Bytes() },
		func(b *Brand) { b.Cover = []byte("invalid image") },
		func(b *Brand) { b.Name = " " },
		func(b *Brand) { b.Button = strings.Repeat("ก", 37) },
		func(b *Brand) { b.Layout = "other" },
		func(b *Brand) { b.Accent = "red" },
		func(b *Brand) { b.Message = strings.Repeat("ก", 181) },
	} {
		b := Brand{Name: "ร้าน", Button: "เข้า", Accent: "#112233", Layout: "center"}
		change(&b)
		if err := b.Normalize(); err == nil {
			t.Fatal("accepted invalid brand")
		}
	}
}
