# Excluded paths for a public tree: raw PostHog and scc CSV exports, DB files,
# old binaries. Shared by scripts/export-public.sh and scripts/sync-public.sh.
exclude_public_tree() {
  dir="$1"
  rm -f "$dir"/docs/data/*.csv
  find "$dir" -type f \( -name '*.db' -o -name '*.db-wal' -o -name '*.db-shm' \) -delete
  rm -f "$dir/app/day-diff-write"
}
