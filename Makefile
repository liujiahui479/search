.PHONY: build fmt tidy lint test mock

PACKAGE = $(shell go list -m)

all: backend testservice

launch: build
	./bin/launch

build:
	go build -tags $(APP)  -buildvcs=false -o bin/ $(PACKAGE)/cmd/launch

backend:
	go build  -buildvcs=false -o bin/ $(PACKAGE)/cmd/backend

testservice:
	go build  -buildvcs=false -o bin/ $(PACKAGE)/cmd/testservice

test:
ifeq ($(APP),plutus_adserver)
	go test -tags $(APP) -coverprofile=coverage.out ./maga/plutus/...
else ifeq ($(APP),zplus_search)
	go test -tags $(APP) -coverprofile=coverage.out ./maga/zplus/...
else
	go test -tags $(APP) -coverprofile=coverage.out ./...
endif

test-backend:
	go test  -coverprofile=coverage.out ./cmd/backend

tidy:
	go mod tidy

plutus:
	go build -tags plutus_adserver  -buildvcs=false -o bin/ $(PACKAGE)/cmd/launch
	go build -o bin/plutus script/plutus/service-cli/main.go
adx:
	go build -tags adx  -buildvcs=false -o bin/ $(PACKAGE)/cmd/launch

search:
	go build -tags zplus_search  -buildvcs=false -o bin/ $(PACKAGE)/cmd/launch

feed:
	go build -tags zplus_feed  -buildvcs=false -o bin/ $(PACKAGE)/cmd/launch

search-gen: tidy
	go run script/gencode/generate_code.go zplus_search
