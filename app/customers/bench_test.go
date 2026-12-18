package customers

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

// BenchmarkSearchName measures the Customers screen default search ("Smith").
func BenchmarkSearchName(b *testing.B) {
	benchDB(b)
	for i := 0; i < b.N; i++ {
		list, err := ListCustomers("Smith")
		if err != nil {
			b.Fatal(err)
		}
		if len(list) == 0 {
			b.Fatal("no customers")
		}
	}
}

// BenchmarkListAll measures the default customers list (no search, 200 rows).
func BenchmarkListAll(b *testing.B) {
	benchDB(b)
	for i := 0; i < b.N; i++ {
		if _, err := ListCustomers(""); err != nil {
			b.Fatal(err)
		}
	}
}
