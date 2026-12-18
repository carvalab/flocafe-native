package receipt

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type kotFixtureCase struct {
	ID          string     `json:"id"`
	Order       KotOrder   `json:"order"`
	Items       []KotItem  `json:"items"`
	StationName string     `json:"stationName"`
	Options     KotOptions `json:"options"`
}

func TestKOTGoldensMatchFloCafe(t *testing.T) {
	fixtureRaw, err := os.ReadFile(filepath.Join("..", "testdata", "kot-fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []kotFixtureCase `json:"cases"`
	}
	if err := json.Unmarshal(fixtureRaw, &fixture); err != nil {
		t.Fatal(err)
	}
	goldenRaw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-kot.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases map[string]struct {
			Lines       []string `json:"lines"`
			BytesBase64 string   `json:"bytesBase64"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) < 4 {
		t.Fatalf("want at least 4 KOT cases, got %d", len(fixture.Cases))
	}
	for _, c := range fixture.Cases {
		t.Run(c.ID, func(t *testing.T) {
			want, ok := golden.Cases[c.ID]
			if !ok {
				t.Fatalf("no golden for %s", c.ID)
			}
			lines, data := BuildKOT(c.Order, c.Items, c.StationName, c.Options)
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

func TestKOTSkipsServedAndReadyItems(t *testing.T) {
	order := KotOrder{OrderNumber: "ORD-1", CreatedAt: "2026-12-16 18:04:05", Type: "dine_in"}
	lines, _ := BuildKOT(order, []KotItem{
		{ProductName: "Old", Quantity: 1, Status: "served"},
		{ProductName: "Ready", Quantity: 1, Status: "ready"},
		{ProductName: "New Dish", Quantity: 1, Status: "pending"},
	}, "Kitchen", KotOptions{Columns: 48, CodePage: "ascii", CutMode: "partial"})
	joined := ""
	for _, l := range lines {
		joined += l + "\n"
	}
	if !contains(joined, "New Dish") {
		t.Fatalf("pending kitchen item missing:\n%s", joined)
	}
	for _, hidden := range []string{"Old", "Ready"} {
		if contains(joined, hidden) {
			t.Errorf("item %q must not print on the ticket:\n%s", hidden, joined)
		}
	}
}

func contains(haystack, needle string) bool {
	return bytes.Contains([]byte(haystack), []byte(needle))
}
