COVERAGE_FILE ?= coverage.out

TARGET ?= fractalflame # CHANGE THIS TO YOUR BINARY NAME

.PHONY: build
build:
	@echo "Выполняется go build для таргета ${TARGET}"
	@mkdir -p .bin
	@go build -o ./bin/${TARGET} ./cmd/${TARGET}

## test: run all tests
.PHONY: test
test:
	@go test -coverpkg='github.com/es-debug/backend-academy-2024-go-template/...' --race -count=1 -coverprofile='$(COVERAGE_FILE)' ./...
	@go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'

COVERAGE_THRESHOLD := 80.0

.PHONY: test coverage

test:
	go test ./...

coverage:
	go test ./... -coverprofile=coverage.out
	@total=$$(go tool cover -func=coverage.out | grep total | grep -Eo '[0-9]+\.[0-9]+'); \
	echo "Total coverage: $$total% (threshold: $(COVERAGE_THRESHOLD)%)"; \
	rm -f coverage.out; \
	awk 'BEGIN {exit !('$$total' >= $(COVERAGE_THRESHOLD))}'; \
	echo "OK"
