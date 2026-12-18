package inventory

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

// BenchmarkListSuppliesPage1 measures the first screen's supply list.
func BenchmarkListSuppliesPage1(b *testing.B) {
	benchDB(b)
	for i := 0; i < b.N; i++ {
		list, err := ListSupplies(SupplyFilter{IncludeInactive: true})
		if err != nil {
			b.Fatal(err)
		}
		_ = list
	}
}

// BenchmarkListMovementsPage1 measures the recent movements page (20 rows).
func BenchmarkListMovementsPage1(b *testing.B) {
	benchDB(b)
	for i := 0; i < b.N; i++ {
		page, err := ListMovements(MovementFilter{PerPage: 20})
		if err != nil {
			b.Fatal(err)
		}
		_ = page
	}
}
