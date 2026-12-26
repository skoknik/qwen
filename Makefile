BINARY := godl

.PHONY: build test fmt vet clean

build:
	go build -o $(BINARY) ./cmd/godl

test:
	go test -v -race ./...

fmt:
	gofmt -w ./cmd ./internal

vet:
	go vet ./...

clean:
	rm -f $(BINARY) $(BINARY).exe coverage.out
