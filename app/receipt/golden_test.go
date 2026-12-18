package receipt

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type fixture struct {
	Order    Order    `json:"order"`
	Bill     Bill     `json:"bill"`
	Business Business `json:"business"`
	Options  Options  `json:"options"`
}

func TestGoldenTicketMatchesFloCafe(t *testing.T) {
	fixtureRaw, err := os.ReadFile(filepath.Join("..", "testdata", "ticket-fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx fixture
	if err := json.Unmarshal(fixtureRaw, &fx); err != nil {
		t.Fatal(err)
	}
	goldenRaw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-ticket.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Lines       []string `json:"lines"`
		BytesBase64 string   `json:"bytesBase64"`
	}
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}
	lines, data, err := Build(fx.Order, fx.Bill, fx.Business, fx.Options)
	if err != nil {
		t.Fatal(err)
	}
	wantBytes, err := base64.StdEncoding.DecodeString(golden.BytesBase64)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != len(golden.Lines) {
		t.Fatalf("lines = %d, want %d\ngot:\n%v\nwant:\n%v", len(lines), len(golden.Lines), lines, golden.Lines)
	}
	for i := range lines {
		if lines[i] != golden.Lines[i] {
			t.Errorf("line %d = %q, want %q", i, lines[i], golden.Lines[i])
		}
	}
	if !bytes.Equal(data, wantBytes) {
		for i := 0; i < len(data) && i < len(wantBytes); i++ {
			if data[i] != wantBytes[i] {
				t.Fatalf("bytes differ at %d: got %02x want %02x (got %d bytes, want %d)", i, data[i], wantBytes[i], len(data), len(wantBytes))
			}
		}
		t.Fatalf("bytes length = %d, want %d", len(data), len(wantBytes))
	}
}
