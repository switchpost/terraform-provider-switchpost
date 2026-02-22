.PHONY: build test lint clean

BIN := terraform-provider-switchpost

build:
	go build -trimpath -ldflags="-s -w" -o $(BIN)

test:
	go test ./...

testacc:
	TF_ACC=1 go test ./... -v -timeout 10m

lint:
	golangci-lint run ./...

clean:
	rm -f $(BIN)
