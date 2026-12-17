.PHONY: test race vet build build-linux

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

build:
	go build ./...

build-linux:
	./scripts/build-linux.sh
