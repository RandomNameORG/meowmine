# Simple Makefile for local dev. `make help` lists everything.

BIN_DIR := bin
LOCAL   := $(BIN_DIR)/meowmine
SSH     := $(BIN_DIR)/meowmine-ssh
SIM     := $(BIN_DIR)/meowmine-sim
CURVE   := $(BIN_DIR)/meowmine-curve
WEB     := $(BIN_DIR)/meowmine-web

FRONTEND_DIR := packages/web/frontend

.PHONY: help build build-sim build-curve build-web run run-web run-web-dev run-sim run-curve run-frequency run-debug ssh test lint vet tidy clean frontend-install frontend-build frontend-dev

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"}; /^[a-zA-Z_-]+:.*##/ { printf "  %-12s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

tidy: ## Run go mod tidy (fetches deps, regenerates go.sum)
	go mod tidy

build: ## Build all local binaries into bin/
	@mkdir -p $(BIN_DIR)
	go build -o $(LOCAL) ./packages/cli/cmd/meowmine
	go build -o $(SSH)   ./packages/cli/cmd/meowmine-ssh
	go build -o $(SIM)   ./packages/cli/cmd/meowmine-sim
	go build -o $(CURVE) ./packages/cli/cmd/meowmine-curve
	go build -o $(WEB)   ./packages/web/cmd/meowmine-web

build-sim: ## Build only the headless simulator
	@mkdir -p $(BIN_DIR)
	go build -o $(SIM) ./packages/cli/cmd/meowmine-sim

build-curve: ## Build only the accelerated curve lab
	@mkdir -p $(BIN_DIR)
	go build -o $(CURVE) ./packages/cli/cmd/meowmine-curve

build-web: ## Build only the 2D web server
	@mkdir -p $(BIN_DIR)
	go build -o $(WEB) ./packages/web/cmd/meowmine-web

run: ## Run the local TUI (equivalent to: go run ./packages/cli/cmd/meowmine)
	go run ./packages/cli/cmd/meowmine

run-debug: ## Run the local TUI with --debug (time multiplier + HUD + cheats)
	go run ./packages/cli/cmd/meowmine --debug

run-web: frontend-build ## Build frontend and run the 2D web server on http://localhost:8080
	go run ./packages/web/cmd/meowmine-web

run-web-dev: ## Vite dev (:5173) with API proxy — start `make run-web` in another shell first
	cd $(FRONTEND_DIR) && npm run dev

frontend-install: ## Install frontend npm deps
	cd $(FRONTEND_DIR) && npm install

frontend-build: ## Build the React frontend (writes packages/web/frontend/dist)
	@if [ ! -d "$(FRONTEND_DIR)/node_modules" ]; then \
		echo "  installing frontend deps (one-time)"; \
		cd $(FRONTEND_DIR) && npm install; \
	fi
	cd $(FRONTEND_DIR) && npm run build

frontend-dev: run-web-dev ## Alias for run-web-dev

run-sim: ## Run the headless simulator for 1h of virtual time (seed=1)
	go run ./packages/cli/cmd/meowmine-sim --ticks=3600 --seed=1

run-curve: ## Compare 8h unattended, office, and engaged curves
	go run ./packages/cli/cmd/meowmine-curve --duration=8h --runs=20 --time-scale=60

run-frequency: ## Compare 8h curves across common check-in frequencies
	go run ./packages/cli/cmd/meowmine-curve --duration=8h --checkpoints=1h,4h,8h --cadences=5m,15m,30m,1h,2h,4h --runs=20 --time-scale=60

ssh: build ## Build and run the SSH server on :23234
	./$(SSH)

test: ## Run all tests
	go test ./...

vet: ## Static analysis
	go vet ./...

lint: vet ## Alias for vet

release: ## Cross-compile stripped release binaries for win/linux/macOS x64+arm64
	@mkdir -p $(BIN_DIR)
	@for target in "windows amd64 .exe" "linux amd64 " "darwin amd64 " "darwin arm64 "; do \
		set -- $$target; os=$$1; arch=$$2; ext=$$3; \
		for spec in "meowmine packages/cli/cmd/meowmine" \
		            "meowmine-ssh packages/cli/cmd/meowmine-ssh" \
		            "meowmine-sim packages/cli/cmd/meowmine-sim" \
		            "meowmine-curve packages/cli/cmd/meowmine-curve" \
		            "meowmine-web packages/web/cmd/meowmine-web"; do \
			set -- $$spec; cmd=$$1; pkg=$$2; \
			echo "  building $$cmd-$$os-$$arch$$ext"; \
			GOOS=$$os GOARCH=$$arch go build -ldflags "-s -w" \
				-o $(BIN_DIR)/$$cmd-$$os-$$arch$$ext ./$$pkg; \
		done; \
	done
	@ls -lh $(BIN_DIR)

clean: ## Remove build artefacts
	rm -rf $(BIN_DIR)
