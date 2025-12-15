CGO_ENABLED=0

build:
	go build -o bin/myip cmd/myip/main.go

run: build
	./bin/myip

test:
	go test -v ./...
