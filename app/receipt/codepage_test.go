package receipt

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAccentedTicketMatchesFloCafePerCodePage(t *testing.T) {
	fixtureRaw, err := os.ReadFile(filepath.Join("..", "testdata", "ticket-fixture-accented.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx fixture
	if err := json.Unmarshal(fixtureRaw, &fx); err != nil {
		t.Fatal(err)
	}
	goldenRaw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-ticket-accented.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		CodePages map[string]struct {
			Lines       []string `json:"lines"`
			BytesBase64 string   `json:"bytesBase64"`
		} `json:"codePages"`
	}
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"cp437", "cp850", "cp858", "windows1252"} {
		t.Run(page, func(t *testing.T) {
			want, ok := golden.CodePages[page]
			if !ok {
				t.Fatalf("golden missing code page %s", page)
			}
			opts := fx.Options
			opts.CodePage = page
			lines, data, err := Build(fx.Order, fx.Bill, fx.Business, opts)
			if err != nil {
				t.Fatal(err)
			}
			wantBytes, err := base64.StdEncoding.DecodeString(want.BytesBase64)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(data, wantBytes) {
				for i := 0; i < len(data) && i < len(wantBytes); i++ {
					if data[i] != wantBytes[i] {
						t.Fatalf("bytes differ at %d: got %02x want %02x (got %d bytes, want %d)", i, data[i], wantBytes[i], len(data), len(wantBytes))
					}
				}
				t.Fatalf("bytes length = %d, want %d", len(data), len(wantBytes))
			}
			if len(lines) != len(want.Lines) {
				t.Fatalf("lines = %d, want %d", len(lines), len(want.Lines))
			}
			for i := range lines {
				if lines[i] != want.Lines[i] {
					t.Errorf("line %d = %q, want %q", i, lines[i], want.Lines[i])
				}
			}
		})
	}
}
