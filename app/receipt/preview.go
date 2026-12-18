package receipt

import (
	"unicode/utf8"

	"github.com/adcondev/poster/pkg/emulator"
	"golang.org/x/text/encoding/charmap"
)

var previewPages = map[byte]*charmap.Charmap{
	0: charmap.CodePage437, 2: charmap.CodePage850, 19: charmap.CodePage858, 16: charmap.Windows1252,
}

// decodeTicketForPreview turns code page text bytes into UTF-8 so the poster
// emulator renders accents. The printer still receives the original bytes.
func decodeTicketForPreview(data []byte) []byte {
	out := make([]byte, 0, len(data))
	page := charmap.CodePage437
	for i := 0; i < len(data); {
		if data[i] == 0x1b && i+2 < len(data) && data[i+1] == 0x74 {
			if p, ok := previewPages[data[i+2]]; ok {
				page = p
			}
			out = append(out, data[i:i+3]...)
			i += 3
			continue
		}
		if data[i] < 0x80 {
			out = append(out, data[i])
			i++
			continue
		}
		out = utf8.AppendRune(out, page.DecodeByte(data[i]))
		i++
	}
	return out
}

// PreviewPNG renders ESC/POS ticket bytes to a PNG image.
func PreviewPNG(data []byte) ([]byte, error) {
	return emulator.RenderBytesToPNG(decodeTicketForPreview(data))
}
