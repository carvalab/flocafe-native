package whatsapp

import (
	"encoding/base64"
	"errors"

	"rsc.io/qr"
)

// qrDataURL renders a QR code as a PNG data URL, like FloCafe's
// QRCode.toDataURL(status.qr, { margin: 1, width: 320 })
// (main/routes/whatsapp.ts:88-102).
func qrDataURL(code string) (string, error) {
	if code == "" {
		return "", errors.New("no QR available")
	}
	c, err := qr.Encode(code, qr.M)
	if err != nil {
		return "", err
	}
	c.Scale = 4
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(c.PNG()), nil
}
