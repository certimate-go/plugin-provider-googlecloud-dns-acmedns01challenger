.PHONY: build test

build:
	GOWORK=off go build -mod=readonly -o googlecloud-dns.exe .

test:
	GOWORK=off go test -mod=readonly ./...
