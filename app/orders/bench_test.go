package orders

import (
	"app/internal/testdb"
	"os"
	"testing"
)

func benchDB(b *testing.B) {
	b.Helper()
	if p := os.Getenv("FLO_BENCH_DB"); p != "" {
		if _, err := os.Stat(p); err != nil {
			b.Skip("no DB for benchmark (set FLO_BENCH_DB or run scripts/copy-db.sh)")
		}
		b.Setenv("FLO_DB", p)
		return
	}
	testdb.Copy(b)
}

// BenchmarkListPage1 measures the default orders list page 1 (no filter, 20 rows).
func BenchmarkListPage1(b *testing.B) {
	benchDB(b)
	for i := 0; i < b.N; i++ {
		page, err := List(Filter{Limit: 20})
		if err != nil {
			b.Fatal(err)
		}
		if len(page.Orders) == 0 {
			b.Fatal("no orders")
		}
	}
}

// BenchmarkListPage1Last30Days measures page 1 of the last-30-days preset.
func BenchmarkListPage1Last30Days(b *testing.B) {
	benchDB(b)
	for i := 0; i < b.N; i++ {
		page, err := List(Filter{StartDate: "30d", Limit: 20})
		if err != nil {
			b.Fatal(err)
		}
		_ = page
	}
}
