build_redditclone:
	go build -o ./build/redditclone ./cmd/redditclone/main.go
	docker compose -f ./docker-compose.yml build

start:
	docker compose -f ./docker-compose.yml -p "redditclone" up -d

stop:
	docker compose -f ./docker-compose.yml -p "redditclone" down

lint:
	golangci-lint -c ../../../.golangci.yml run ./cmd/redditclone/... ./pkg/... --skip-files='.*_test\.go'

html:
	go test -coverprofile=cover.out -count=1 -v ./...
	go tool cover -html=cover.out -o cover.html
