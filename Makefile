APP_NAME=go-cache
CMD_PATH=./cmd/server/main.go

.PHONY: build run test bench lint clean

build:
	go build -o $(APP_NAME) $(CMD_PATH)

run:
	go run $(CMD_PATH)

test:
	go test -v -race ./internal/...

bench:
	go test -bench=. -benchmem ./internal/...

clean:
	rm -f $(APP_NAME)
	go clean


lint:
	golangci-lint run