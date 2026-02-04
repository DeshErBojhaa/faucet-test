BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
COMMIT := $(shell git log -1 --format='%H')
APPNAME := testchain
BUILDDIR ?= $(CURDIR)/build

export GO111MODULE = on

# don't override user values
ifeq (,$(VERSION))
  VERSION := $(shell git describe --exact-match 2>/dev/null)
  # if VERSION is empty, then populate it with branch's name and raw commit hash
  ifeq (,$(VERSION))
    VERSION := $(BRANCH)-$(COMMIT)
  endif
endif

#################
###  Build    ###
#################

build_tags = netgo
build_tags += $(BUILD_TAGS)
build_tags := $(strip $(build_tags))

whitespace :=
whitespace += $(whitespace)
comma := ,
build_tags_comma_sep := $(subst $(whitespace),$(comma),$(build_tags))

# Update the ldflags with the app, client & server names
ldflags = -X github.com/cosmos/cosmos-sdk/version.Name=$(APPNAME) \
	-X github.com/cosmos/cosmos-sdk/version.AppName=$(APPNAME)d \
	-X github.com/cosmos/cosmos-sdk/version.Version=$(VERSION) \
	-X github.com/cosmos/cosmos-sdk/version.Commit=$(COMMIT) \
	-X "github.com/cosmos/cosmos-sdk/version.BuildTags=$(build_tags_comma_sep)"

ldflags += $(LDFLAGS)
ldflags := $(strip $(ldflags))

BUILD_FLAGS := -tags "$(build_tags)" -ldflags '$(ldflags)' -trimpath

##############
###  Test  ###
##############

test-unit:
	@echo Running unit tests...
	@go test -mod=readonly -v -timeout 30m ./...

test-race:
	@echo Running unit tests with race condition reporting...
	@go test -mod=readonly -v -race -timeout 30m ./...

test-cover:
	@echo Running unit tests and creating coverage report...
	@go test -mod=readonly -v -timeout 30m -coverprofile=$(COVER_FILE) -covermode=atomic ./...
	@go tool cover -html=$(COVER_FILE) -o $(COVER_HTML_FILE)
	@rm $(COVER_FILE)

bench:
	@echo Running unit tests with benchmarking...
	@go test -mod=readonly -v -timeout 30m -bench=. ./...

test: govet govulncheck test-unit

.PHONY: test test-unit test-race test-cover bench

#################
###  Install  ###
#################

all: build

BUILD_TARGETS := build install

build: BUILD_ARGS=-o $(BUILDDIR)/

$(BUILD_TARGETS): go.sum $(BUILDDIR)/
	@echo "--> $@ $(APPNAME)d"
	@go $@ -mod=readonly $(BUILD_FLAGS) $(BUILD_ARGS) ./cmd/$(APPNAME)d

$(BUILDDIR)/:
	@mkdir -p $(BUILDDIR)/

go.sum: go.mod
	@echo "--> ensure dependencies have not been modified"
	@go mod verify

.PHONY: all build install

##################
###  Protobuf  ###
##################

# Use this proto-image if you do not want to use Ignite for generating proto files
protoVer=0.15.1
protoImageName=ghcr.io/cosmos/proto-builder:$(protoVer)
protoImage=$(DOCKER) run --rm -v $(CURDIR):/workspace --workdir /workspace $(protoImageName)

proto-tools:
	@echo "Installing protobuf tools..."
	@mkdir -p bin
	@GOBIN=$(CURDIR)/bin go install github.com/grpc-ecosystem/grpc-gateway/protoc-gen-grpc-gateway@latest
	@GOBIN=$(CURDIR)/bin go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

proto-gen: proto-tools
	@echo "Generating protobuf files..."
	@ignite generate proto-go --yes

.PHONY: proto-tools proto-gen

#################
###  Linting  ###
#################

golangci_lint_cmd=golangci-lint
golangci_version=v1.61.0

lint:
	@echo "--> Running linter"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(golangci_version)
	@$(golangci_lint_cmd) run ./... --timeout 15m

lint-fix:
	@echo "--> Running linter and fixing issues"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(golangci_version)
	@$(golangci_lint_cmd) run ./... --fix --timeout 15m

.PHONY: lint lint-fix

###################
### Development ###
###################

govet:
	@echo Running go vet...
	@go vet ./...

govulncheck:
	@echo Running govulncheck...
	@go install golang.org/x/vuln/cmd/govulncheck@latest
	@govulncheck ./...

.PHONY: govet govulncheck

###################
#### Simulation ###
###################

test-sim-nondeterminism:
	@echo Running simulation tests with non-determinism...
	@go test -mod=readonly ./app -run TestAppStateDeterminism -Enabled=true -NumBlocks=100 -BlockSize=100 -Commit=true -Seed=20 -Period=5 -v -timeout 1h

test-sim-bench:
	@echo Running simulation tests with benchmarking...
	@go test -mod=readonly ./app -run BenchmarkSimulation -Enabled=true -NumBlocks=100 -BlockSize=100 -Commit=true -Seed=20 -Period=5 -v -timeout 1h

test-sim-import-export:
	@echo Running simulation tests with import/export...
	@go test -mod=readonly ./app -run TestAppImportExport -Enabled=true -NumBlocks=100 -BlockSize=100 -Commit=true -Seed=20 -Period=5 -v -timeout 1h

test-sim-invariants:
	@echo Running simulation tests with invariants...
	@go test -mod=readonly ./app -run BenchmarkInvariants -Enabled=true -NumBlocks=100 -BlockSize=100 -Commit=true -Seed=20 -Period=5 -v -timeout 1h

test-sim-all:
	@echo Running all simulation tests...
	@make test-sim-nondeterminism
	@make test-sim-bench
	@make test-sim-import-export
	@make test-sim-invariants

e2e-faucet:
	@./contrib/faucet-e2e.sh

.PHONY: test-sim-nondeterminism test-sim-bench test-sim-import-export test-sim-invariants test-sim-all e2e-faucet
