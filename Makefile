build:
	@go build -o bin/p2ppoker

run: build
	@./bin/p2ppoker

test:
	go test -v ./...