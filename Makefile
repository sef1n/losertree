.PHONY: check check-ci fmt fmt-check vet tidy test test-race test-ptr test-cover test-bench test-fuzz-cycle

SHELL := /bin/bash
.SHELLFLAGS := -euo pipefail -c

TAGS ?=
TAGSp = -tags=${TAGS}

# Bench params
BTime ?= 1s
BCount ?= 10
BName ?= MergePop

# Packages to bench
BUnsafe ?=
BSafe ?=
BGoloser ?=
BHeap ?=

# Fuzz params
FTime ?= 1m

check: fmt-check vet test test-race test-ptr

check-ci: check test-fuzz-cycle

fmt:
	gofmt -w .

fmt-check:
	@diff=$$(gofmt -l .); \
	if [ -n "$$diff" ]; then \
		echo "The files are not formatted"; \
		echo "$$diff"; \
		exit 1; \
	fi

vet:
	go vet $(TAGSp) ./...

tidy:
	go mod tidy -diff

test:
	go test $(TAGSp) ./...

test-race:
	go test $(TAGSp) -race ./...

test-ptr:
	go test $(TAGSp) -gcflags=all=-d=checkptr=2 ./...

test-cover:
	go test $(TAGSp) -coverprofile=c.out ./...
	go tool cover -func=c.out

bench:
	@if [ -n "$(BUnsafe)" ]; then \
		go test -bench='$(BName)' -benchtime=$(BTime) -count=$(BCount) -run='^$$' -benchmem ./benchmarks/losertree/ | sed -u '/^pkg:/d' | tee losertreeUnsafe.bench; \
	fi

	@if [ -n "$(BSafe)" ]; then \
		go test -bench='$(BName)' -benchtime=$(BTime) -count=$(BCount) -run='^$$' -benchmem -tags safe ./benchmarks/losertree/ | sed -u '/^pkg:/d' | tee losertreeSafe.bench; \
	fi

	@if [ -n "$(BGoloser)" ]; then \
		go test -bench='$(BName)' -benchtime=$(BTime) -count=$(BCount) -run='^$$' -benchmem ./benchmarks/goloser/ | sed -u '/^pkg:/d' | tee goloser.bench; \
	fi

	@if [ -n "$(BHeap)" ]; then \
		go test -bench='$(BName)' -benchtime=$(BTime) -count=$(BCount) -run='^$$' -benchmem ./benchmarks/heap/ | sed -u '/^pkg:/d' | tee heap.bench; \
	fi

benchstat:
	benchstat losertreeUnsafe.bench losertreeSafe.bench goloser.bench heap.bench

test-fuzz-cycle:
	go test $(TAGSp) -fuzz=FuzzCycle -fuzztime=$(FTime) .

