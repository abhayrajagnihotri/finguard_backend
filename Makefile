.PHONY: run build clean

run:
	go run ./cmd/api

build:
	go build -o bin/finguard ./cmd/api

clean:
	rm -rf bin/
