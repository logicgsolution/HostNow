package qr

import (
	"fmt"

	qrcode "github.com/skip2/go-qrcode"
)

// RenderTerminal converts a URL into a compact, scannable Unicode QR string for terminal display.
func RenderTerminal(content string) (string, error) {
	q, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("generate qr: %w", err)
	}
	return q.ToSmallString(false), nil
}

// WritePNG writes a high-contrast QR code PNG image (with quiet zone) to filePath.
func WritePNG(content, filePath string, sizePx int) error {
	if sizePx <= 0 {
		sizePx = 512
	}
	if err := qrcode.WriteFile(content, qrcode.Medium, sizePx, filePath); err != nil {
		return fmt.Errorf("write qr png: %w", err)
	}
	return nil
}
