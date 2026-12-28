.PHONY: all check fmt vet lint test fuzz cover bench build clean

all: check build

check: fmt vet lint test

fmt:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run gofmt -w ." && exit 1)

vet:
	go vet ./...

lint:
	golangci-lint run ./...

test:
	go test -race -count=1 ./...

fuzz:
	go test -run='^$$' -fuzz=FuzzEval -fuzztime=30s .

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

bench:
	go test -run='^$$' -bench=. -benchmem .

build:
	go build -o bin/ipsum ./cmd/ipsum

clean:
	go clean
	rm -rf bin coverage.out
