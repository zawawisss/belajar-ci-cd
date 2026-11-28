APP := gin
BIN := bin/server

.PHONY: help tidy fmt fmt-check vet test cover build run docker ci clean

help: ## tampilkan daftar perintah
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

tidy: ## rapikan go.mod/go.sum
	go mod tidy

fmt: ## format semua kode
	gofmt -l -w .

fmt-check: ## gagal kalau ada file belum diformat
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "Belum diformat:"; echo "$$out"; exit 1; fi

vet: ## analisis statis
	go vet ./...

test: ## jalankan unit test + race detector
	go test -race -cover ./...

cover: ## buat laporan coverage HTML
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

build: ## build binary linux
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) ./$(APP)

run: ## jalankan app lokal
	go run ./$(APP)

docker: ## build image lokal
	docker build -t golang-gin:local .

ci: fmt-check vet test build ## semua gate CI dalam satu perintah

clean:
	rm -rf bin coverage.out coverage.html
