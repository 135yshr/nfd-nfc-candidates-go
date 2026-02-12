# nfd-nfc-candidates-go

A tiny Go utility + tests to help you **list Unicode characters where NFC != NFD**.
This is useful for the classic macOS filename issue where the filesystem tends to store names in a decomposed form.

## What it does

- `cmd/nfdlist`: enumerate code points in common ranges and output rows where `norm.NFC != norm.NFD`
- `internal/normutil`: helper functions + a couple tests you can copy into your project

## Install / Run

```bash
go mod tidy
go test ./...

# Print Japanese candidates as TSV to stdout
go run ./cmd/nfdlist -block=japanese -format=tsv

# Save Latin-1 candidates as CSV
go run ./cmd/nfdlist -block=latin1 -format=csv -out latin1_candidates.csv

# Hangul is large; use -limit
go run ./cmd/nfdlist -block=hangul -format=json -limit=2000 -out hangul_head_2000.json
```

## Practical tip (macOS + Git)

If you hit filename mismatches across OSes, the following setting can help on macOS:

```bash
git config --global core.precomposeunicode true
```

(Still: do app-side normalization if you compare keys/paths.)
