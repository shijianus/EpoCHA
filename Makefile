export GOTOOLCHAIN := local

.PHONY: check build run
check:
	test -z "$$(gofmt -l server.go server_test.go)"
	go vet ./...
	go test -count=1 ./...
	CGO_ENABLED=1 go test -race -count=1 ./...
	node --check web/app.js

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/epocha-foundation .

run: build
	./bin/epocha-foundation -listen 0.0.0.0:8500
