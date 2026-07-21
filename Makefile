BINARY := describe_vpc
CMD    := ./cmd/describe_vpc

.PHONY: build
build:
	go build -o $(BINARY) $(CMD)

.PHONY: fmt
fmt:
	gofmt -l .

.PHONY: vet
vet:
	go vet ./...

.PHONY: test
test:
	go test ./...

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: check
check: fmt vet test lint

.PHONY: clean
clean:
	rm -f $(BINARY)
