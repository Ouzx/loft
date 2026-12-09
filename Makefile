STATICCHECK := go run honnef.co/go/tools/cmd/staticcheck@v0.8.2

.PHONY: lint test build

lint:
	test -z "$$(gofmt -l .)"
	go vet ./...
	$(STATICCHECK) ./...

test:
	go test -race ./...

build:
	go build -o loft .
