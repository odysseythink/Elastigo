.PHONY: build test run clean lint

build:
	mkdir -p bin
	go build -o bin/esgo ./cmd/esgo

test:
	go test ./...

run: build
	./bin/esgo

clean:
	rm -rf bin

lint:
	golangci-lint run ./...
