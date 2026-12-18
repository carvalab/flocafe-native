package expenses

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

// BenchmarkListPage1 measures expenses page 1 for a one-month range (50 rows).
func BenchmarkListPage1(b *testing.B) {
	benchDB(b)
	for i := 0; i < b.N; i++ {
		page, err := ListExpenses(ExpenseFilter{From: "2026-11-17", To: "2026-12-16", Status: "active", Limit: 50})
		if err != nil {
			b.Fatal(err)
		}
		_ = page
	}
}

// BenchmarkSummary measures the incurred/paid/due totals for the same range.
func BenchmarkSummary(b *testing.B) {
	benchDB(b)
	for i := 0; i < b.N; i++ {
		sum, err := SummarizeExpenses(ExpenseFilter{From: "2026-11-17", To: "2026-12-16"})
		if err != nil {
			b.Fatal(err)
		}
		_ = sum
	}
}
