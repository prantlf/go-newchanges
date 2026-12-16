PCRE2_STATIC:=$(shell pkg-config --variable=libdir libpcre2-8)
BUILD_ENV:=CGO_ENABLED=1 CGO_LDFLAGS="-L$(PCRE2_STATIC)" CGO_CFLAGS="-DPCRE2_STATIC"
GOFLAGS=
ifeq (1,${RELEASE})
	GOFLAGS:=$(GOFLAGS) -buildvcs=false -trimpath
endif
OS_NAME:=$(shell uname -s)
LDFLAGS=
ifeq (Linux,$(OS_NAME))
	LDFLAGS:=$(LDFLAGS) -extldflags=-static
endif
ifeq (1,${RELEASE})
	LDFLAGS:=$(LDFLAGS) -s -w
endif
EXE:=$(shell go env GOEXE)

all: check build test

check:
	gofmt -l -w .
	go vet ./...

build:
	$(BUILD_ENV) go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o newchanges$(EXE) .

test:
	go test ./...
	./test.sh

clean:
	go clean ./...
	rm -rf newchanges newchanges.exe

upgrade:
	go get -u
	go mod tidy

.PHONY: check build test clean upgrade
