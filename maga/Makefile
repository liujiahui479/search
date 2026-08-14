.PHONY: fmt tidy lint test mock

GO_PACKAGE = $(shell go list -m)

all: tidy test

# Enforce a stricter format than gofmt and goimports
fmt: install-gofumpt
	gofumpt -w .

tidy:
	go mod tidy || go mod tidy || go mod tidy

lint: install-golangci-lint
	golangci-lint run

test:
	go test -coverprofile=coverage.out ./...

zag-gen:
	go run zag_gen.go

tag:
	git tag $(shell git tag --sort=-v:refname | head -n 1 | awk -F. '{print $$1"."$$2"."$$3+1}')

# install is a helper function to install command if not found
# $(1): command name
# $(2): install command
define install
@if ! command -v $(1) &> /dev/null; then \
  $(2); \
 fi
endef

# go_install is a helper function to install go binary package if command not found
# $(1): command name
# $(2): package name
define go_install
@$(call install,$(1),go install $(2))
endef

# Installation commands

install-goimports:
	$(call go_install,goimports,golang.org/x/tools/cmd/goimports@latest)

install-gomock:
	$(call go_install,mockgen,go.uber.org/mock/mockgen@latest)

install-golangci-lint:
	$(call go_install,golangci-lint,github.com/golangci/golangci-lint/cmd/golangci-lint@latest)

install-gofumpt:
	$(call go_install,gofumpt,mvdan.cc/gofumpt@latest)

# Generate mocks
mock: install-gomock
	mockgen -package mocks -destination mocks/TagServiceClient.go git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core TagServiceClient
	mockgen -package mocks -destination mocks/Cmdable.go github.com/go-redis/redis/v8 Cmdable

gen:
	#protoc --gofast_out=./gen-go/tanx/ ./proto/tanx_rta.proto