SQLC := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0
STATICCHECK := go run honnef.co/go/tools/cmd/staticcheck@v0.8.2

.PHONY: lint test build generate

# sqlc diff fails when the generated code is behind its queries.
lint:
	test -z "$$(gofmt -l .)"
	go vet ./...
	$(STATICCHECK) ./...
	$(SQLC) diff

test:
	go test -race ./...

build:
	go build -o loft .

generate:
	$(SQLC) generate
