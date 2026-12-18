package receipt

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Golden receipts rendered by FloCafe's own classic renderer for the receipt
// features (order number, customer, locale date, currency fallback, cash
// projection, tax before service charge). Written by
// scripts/golden-receipts-from-flocafe.ts.
func TestReceiptsFeatureGoldensMatchFloCafe(t *testing.T) {
	fixtureRaw, err := os.ReadFile(filepath.Join("..", "testdata", "receipts-fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixtures struct {
		Cases []struct {
			ID       string   `json:"id"`
			Order    Order    `json:"order"`
			Bill     Bill     `json:"bill"`
			Business Business `json:"business"`
			Options  Options  `json:"options"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(fixtureRaw, &fixtures); err != nil {
		t.Fatal(err)
	}
	goldenRaw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-receipts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases map[string]struct {
			Lines       []string `json:"lines"`
			BytesBase64 string   `json:"bytesBase64"`
			Warnings    []any    `json:"warnings"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}
	if len(fixtures.Cases) < 8 {
		t.Fatalf("fixture has %d cases, want 8+", len(fixtures.Cases))
	}
	for _, fx := range fixtures.Cases {
		t.Run(fx.ID, func(t *testing.T) {
			want, ok := golden.Cases[fx.ID]
			if !ok {
				t.Fatalf("golden missing case %s", fx.ID)
			}
			lines, data, err := Build(fx.Order, fx.Bill, fx.Business, fx.Options)
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != len(want.Lines) {
				t.Fatalf("lines = %d, want %d\ngot:\n%v\nwant:\n%v", len(lines), len(want.Lines), lines, want.Lines)
			}
			for i := range lines {
				if lines[i] != want.Lines[i] {
					t.Errorf("line %d = %q, want %q", i, lines[i], want.Lines[i])
				}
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
		})
	}
}
