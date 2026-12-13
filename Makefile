.PHONY: build run test tidy vet docker-build docker-up docker-down clean

BINARY_NAME=meowguardians

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BINARY_NAME) .

run: build
	./$(BINARY_NAME)

test:
	go test -v -race ./...

vet:
	go vet ./...

tidy:
	go mod tidy

docker-build:
	docker build -t $(BINARY_NAME):latest .

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

clean:
	rm -f $(BINARY_NAME)
