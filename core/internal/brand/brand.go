// Package brand describes host-owned artwork. It never changes the installed
// Mini App's files, its permissions or the guest session policy.
package brand

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Brand struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Button  string `json:"button"`
	Accent  string `json:"accent"`
	Layout  string `json:"layout"`
	Welcome bool   `json:"welcome"`
	Logo    []byte `json:"logo,omitempty"`
	Cover   []byte `json:"cover,omitempty"`
}

var hexColor = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

func (b *Brand) Normalize() error {
	b.Name = strings.TrimSpace(b.Name)
	b.Message = strings.TrimSpace(b.Message)
	b.Button = strings.TrimSpace(b.Button)
	if b.Name == "" || b.Button == "" || utf8.RuneCountInString(b.Name) > 64 ||
		utf8.RuneCountInString(b.Message) > 180 || utf8.RuneCountInString(b.Button) > 36 ||
		strings.IndexFunc(b.Name+b.Button, unicode.IsControl) >= 0 ||
		!hexColor.MatchString(b.Accent) || b.Layout != "center" && b.Layout != "banner" {
		return errors.New("invalid brand settings")
	}
	var err error
	b.Logo, err = canonicalImage(b.Logo, true)
	if err != nil {
		return fmt.Errorf("logo: %w", err)
	}
	b.Cover, err = canonicalImage(b.Cover, false)
	return err
}

// Only decode bounded raster images, then re-encode without file metadata.
func canonicalImage(src []byte, logo bool) ([]byte, error) {
	if len(src) == 0 {
		return nil, nil
	}
	maxSide, maxSize := 1440, 2<<20
	if logo {
		maxSide, maxSize = 400, 768<<10
	}
	invalid := errors.New("use a smaller PNG or JPEG")
	if len(src) > maxSize {
		return nil, invalid
	}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(src))
	if err != nil || (kind != "png" && kind != "jpeg") || cfg.Width > maxSide || cfg.Height > maxSide {
		return nil, invalid
	}
	decoded, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, invalid
	}
	var out bytes.Buffer
	if logo {
		err = png.Encode(&out, decoded)
	} else {
		err = jpeg.Encode(&out, decoded, &jpeg.Options{Quality: 86})
	}
	if err != nil || out.Len() > maxSize {
		return nil, invalid
	}
	return out.Bytes(), nil
}
