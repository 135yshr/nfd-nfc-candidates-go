This folder can hold generated candidate lists (JSON/CSV) if you want to commit them.

Example (Japanese):
  go run ./cmd/nfdlist -block=japanese -format=json -out=./testdata/japanese_candidates.json

Example (Latin-1):
  go run ./cmd/nfdlist -block=latin1 -format=csv -out=./testdata/latin1_candidates.csv
