run:
	go run ./cmd/loader --pattern="sample_data/*.tsv"

dry-run:
	go run ./cmd/loader --pattern="sample_data/*.tsv" --dry

build:
	go build -o bin/loader ./cmd/loader