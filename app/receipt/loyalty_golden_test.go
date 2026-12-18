package receipt

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLoyaltyTicketMatchesFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "ticket-fixture-loyalty.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Order    Order    `json:"order"`
		Bill     Bill     `json:"bill"`
		Business Business `json:"business"`
		Options  Options  `json:"options"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	var extra struct {
		Business struct {
			PointsEarned   float64  `json:"points_earned"`
			PointsRedeemed float64  `json:"points_redeemed"`
			PointsBalance  *float64 `json:"points_balance"`
		} `json:"business"`
	}
	if err := json.Unmarshal(raw, &extra); err != nil {
		t.Fatal(err)
	}
	fx.Bill.PointsEarned = extra.Business.PointsEarned
	fx.Bill.PointsRedeemed = extra.Business.PointsRedeemed
	fx.Bill.PointsBalance = extra.Business.PointsBalance
	goldenRaw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-ticket-loyalty.json"))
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
	if len(lines) != len(golden.Lines) {
		t.Fatalf("lines = %d, want %d\ngot:\n%v\nwant:\n%v", len(lines), len(golden.Lines), lines, golden.Lines)
	}
	for i := range lines {
		if lines[i] != golden.Lines[i] {
			t.Errorf("line %d = %q, want %q", i, lines[i], golden.Lines[i])
		}
	}
	wantBytes, err := base64.StdEncoding.DecodeString(golden.BytesBase64)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, wantBytes) {
		t.Fatalf("bytes differ: got %d bytes, want %d", len(data), len(wantBytes))
	}
}
