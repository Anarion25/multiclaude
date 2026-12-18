.PHONY: run build test db demo

run:
	go run .

build:
	go build -o bin/MultiClaude .

test:
	go test ./...

db:
	createdb -p 5433 multiclaude || true

demo:
	mkdir -p $(HOME)/MultiClaude/status
	cp docs/exemples/*.json $(HOME)/MultiClaude/status/
