VERSION?=$(shell git describe --tags --always 2>/dev/null || echo dev)

# Generator versions. Kept in one place so CI and laptops agree.
WIRE_VERSION=v0.7.0
BUF_VERSION=v1.76.0

.PHONY: init
# init env
init:
	go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	go install github.com/google/wire/cmd/wire@$(WIRE_VERSION)

.PHONY: lint
# lint proto definitions
lint:
	buf lint

.PHONY: config
# generate internal proto
config:
	buf generate --template buf.gen.config.yaml

.PHONY: api
# generate api proto and openapi document
api:
	buf generate --template buf.gen.yaml

.PHONY: build
# build
build:
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/ ./...

.PHONY: test
# run tests
test:
	go test -race ./...

.PHONY: generate
# generate wire code
generate:
	go generate ./...
	cd cmd/server && go run github.com/google/wire/cmd/wire@$(WIRE_VERSION)
	go mod tidy

.PHONY: all
# generate all
all:
	make api
	make config
	make generate

.PHONY: docker
# build docker image
docker:
	docker build -t kratos-layout:$(VERSION) .

# show help
help:
	@echo ''
	@echo 'Usage:'
	@echo ' make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
