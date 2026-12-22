.PHONY: check check-ci fmt fmt-check vet tidy clean test test-race test-ptr test-cover bench benchstat test-fuzz test-fuzz-cycle test-fuzz-all generate

SHELL := /bin/bash
.SHELLFLAGS := -euo pipefail -c
GO ?= go
BENCHSTAT ?= benchstat

TAGS ?=
TAGSp = -tags=${TAGS}

# Bench params
BTime ?= 1s
BCount ?= 10
BName ?= MergePop

# Packages to bench
BUnsafe ?= 1
BSafe ?= 1
BGoloser ?= 1
BHeap ?= 1

# Fuzz params
FTime ?= 1m
FFunc ?= FuzzCycleInt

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
	$(GO) vet $(TAGSp) ./...

tidy:
	$(GO) mod tidy -diff

test:
	$(GO) test $(TAGSp) ./...

clean:
	rm -f *.bench c.out coverage.html

test-race:
	$(GO) test $(TAGSp) -race ./...

test-ptr:
	$(GO) test $(TAGSp) -gcflags=all=-d=checkptr=2 ./...

test-cover:
	$(GO) test $(TAGSp) -coverprofile=c.out ./...
	$(GO) tool cover -func=c.out

test-fuzz:
	$(GO) test $(TAGSp) -run='^$$' -fuzz='^$(FFunc)$$' -fuzztime=$(FTime) .

test-fuzz-all:
	FUZZ_TESTS="$(FTargets)" FUZZ_TIME="$(FTime)" GO="$(GO)" TAGS="$(TAGS)" bash scripts/fuzz.sh

bench:
	@if [ -n "$(BUnsafe)" ]; then \
		$(GO) test -bench='$(BName)' -benchtime=$(BTime) -count=$(BCount) -run='^$$' -benchmem ./benchmarks/losertree/ | sed -u '/^pkg:/d' | tee losertreeUnsafe.bench; \
	fi

	@if [ -n "$(BSafe)" ]; then \
		$(GO) test -bench='$(BName)' -benchtime=$(BTime) -count=$(BCount) -run='^$$' -benchmem -tags safe ./benchmarks/losertree/ | sed -u '/^pkg:/d' | tee losertreeSafe.bench; \
	fi

	@if [ -n "$(BGoloser)" ]; then \
		$(GO) test -bench='$(BName)' -benchtime=$(BTime) -count=$(BCount) -run='^$$' -benchmem ./benchmarks/goloser/ | sed -u '/^pkg:/d' | tee goloser.bench; \
	fi

	@if [ -n "$(BHeap)" ]; then \
		$(GO) test -bench='$(BName)' -benchtime=$(BTime) -count=$(BCount) -run='^$$' -benchmem ./benchmarks/heap/ | sed -u '/^pkg:/d' | tee heap.bench; \
	fi

benchstat:
	$(BENCHSTAT) losertreeUnsafe.bench losertreeSafe.bench goloser.bench heap.bench

generate:
	@command -v genny >/dev/null || { echo "install: go install github.com/cheekybits/genny@latest"; exit 1; }
	$(GO) generate ./genericTemplate
