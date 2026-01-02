lets:
	go mod download
	go run ./cmd/main.go

run:
	go run ./cmd/main.go

test:
	go test -v ./...

downup:
	docker compose down
	docker compose up --build
