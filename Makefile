ifeq ($(OS),Windows_NT)
$(error BLOCKED: Linux required; Windows tests, builds and deployment previews are prohibited)
endif
ifneq ($(shell uname -s),Linux)
$(error BLOCKED: Linux required)
endif

export GOTOOLCHAIN := local

.PHONY: check build run
check:
	test -z "$$(gofmt -l -- *.go)"
	go vet ./...
	go test -count=1 ./...
	CGO_ENABLED=1 go test -race -count=1 ./...
	for file in web/*.js; do node --check "$$file"; done
	node --test linux-policy.test.mjs
	node --test texture-playback.test.mjs

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/epocha-foundation .

run: build
	./bin/epocha-foundation -listen 0.0.0.0:8500 -config ../private/config.json -db ../data/api.db
