STEP ?= 00-hello
FROM ?= 04-lists
TO ?= 05-composition

.PHONY: run build vet fmt check test diff list

run:
	go run ./steps/$(STEP)

build:
	go build ./...

vet:
	go vet ./...

fmt:
	gofmt -l .

check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)
	go vet ./...
	go build ./...
	go test ./...

test:
	go test ./...

diff:
	diff -ru steps/$(FROM) steps/$(TO)

list:
	@ls steps
