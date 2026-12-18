package dashboard

import (
	"os"
	"testing"

	"app/internal/testdb"
)

// BenchmarkLast30Days measures the dashboard for the last-30-days preset.
func BenchmarkLast30Days(b *testing.B) {
	b.Helper()
	if p := os.Getenv("FLO_BENCH_DB"); p != "" {
		if _, err := os.Stat(p); err != nil {
			b.Skip("no DB for benchmark (set FLO_BENCH_DB or run scripts/copy-db.sh)")
		}
		b.Setenv("FLO_DB", p)
	} else {
		testdb.Copy(b)
	}
	for i := 0; i < b.N; i++ {
		s, err := Get("30d", "")
		if err != nil {
			b.Fatal(err)
		}
		_ = s
	}
}
