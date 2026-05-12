package xray

import "github.com/skip2/go-qrcode"

func BuildQRPNG(text string, size int) ([]byte, error) {
	return qrcode.Encode(text, qrcode.Medium, size)
}
