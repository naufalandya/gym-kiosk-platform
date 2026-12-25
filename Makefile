# GymOps — Makefile
# Jalankan `make` atau `make help` untuk lihat daftar perintah.

# Bootstrap superadmin (dipakai oleh `make run-seeded`).
# Override dari command line: make run-seeded ADMIN_EMAIL=... ADMIN_PASSWORD=...
ADMIN_EMAIL    ?= whatiwillbein1000days@gmail.com
ADMIN_PASSWORD ?= Phoeblex25*
ADMIN_NAME     ?= Owner
HTTP_ADDR      ?= :8080

.DEFAULT_GOAL := help

.PHONY: help run run-seeded web install build build-server build-web test test-server test-web vet check clean

help: ## Tampilkan daftar perintah
	@echo "GymOps make targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  make %-12s %s\n", $$1, $$2}'

run: ## Jalankan backend Go (akan minta email/password superadmin lewat wizard kalau belum ada)
	cd server && go run ./cmd/api

run-seeded: ## Jalankan backend dengan superadmin di-seed otomatis via env var
	cd server && \
	GYMOPS_HTTP_ADDR=$(HTTP_ADDR) \
	GYMOPS_ADMIN_EMAIL=$(ADMIN_EMAIL) \
	GYMOPS_ADMIN_PASSWORD=$(ADMIN_PASSWORD) \
	GYMOPS_ADMIN_NAME=$(ADMIN_NAME) \
	go run ./cmd/api

web: ## Jalankan web admin (Vite dev server)
	cd web && pnpm dev

install: ## Install dependency web
	cd web && pnpm install

build: build-server build-web ## Build backend + web

build-server: ## Build binary backend Go
	cd server && go build ./...

build-web: ## Build web admin (tsc + vite)
	cd web && pnpm build

test: test-server test-web ## Jalankan semua test

test-server: ## Test backend Go
	cd server && go test ./...

test-web: ## Test web
	cd web && pnpm test

vet: ## go vet backend
	cd server && go vet ./...

check: ## Type-check web
	cd web && pnpm check

clean: ## Hapus artefak build web
	cd web && rm -rf dist
