package pos

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestTicketPreviewRendersPNG(t *testing.T) {
	copyDB(t)
	dir := t.TempDir()
	t.Setenv("FLO_TICKET_DIR", dir)
	res, err := Checkout(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 2}}}, "tbl-1c27b5d3", "1", 700)
	if err != nil {
		t.Fatal(err)
	}
	path, err := TicketPreview(res.BillID)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != dir || filepath.Ext(path) != ".png" {
		t.Fatalf("preview path = %q", path)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatal("PNG file is empty")
	}
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
		t.Fatalf("PNG bounds = %v", img.Bounds())
	}
}
