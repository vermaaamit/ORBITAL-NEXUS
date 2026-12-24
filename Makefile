GO ?= /home/amitverma/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.24.0.linux-amd64/bin/go
ifeq ($(wildcard $(GO)),)
  GO := go
endif

OAPI_CODEGEN ?= $(CURDIR)/.bin/oapi-codegen
MODULES := platform-core network-domain intelligence operations gateway
DATA_DIR ?= $(CURDIR)/data

.PHONY: help tools generate build vet fmt run-all stop-all demo docker-up docker-down clean

help:
	@echo "ORBITAL-NEXUS Makefile targets:"
	@echo "  make tools        Build local oapi-codegen binary into .bin/"
	@echo "  make generate     Regenerate api/ and client/ code for all 5 Go modules"
	@echo "  make build        Compile all 5 Go module servers into .bin/"
	@echo "  make vet          Run go vet across all modules"
	@echo "  make fmt          Format Go source files"
	@echo "  make run-all      Start all 5 services locally (low-RAM embedded store mode)"
	@echo "  make stop-all     Stop locally running services"
	@echo "  make demo         Run the 16-step 5G degradation & recovery E2E script"
	@echo "  make docker-up    Start full stack via deploy/docker-compose.yml"
	@echo "  make docker-down  Stop Docker Compose stack"
	@echo "  make clean        Remove .bin/, logs/, .pids/"

tools:
	@mkdir -p .bin
	$(GO) build -C /home/amitverma/go/pkg/mod/github.com/oapi-codegen/oapi-codegen/v2@v2.4.1 -o $(OAPI_CODEGEN) ./cmd/oapi-codegen
	@$(OAPI_CODEGEN) -version

generate:
	@for m in $(MODULES); do \
		echo "==> Generating OpenAPI code for $$m"; \
		cd $(CURDIR)/services/$$m && \
		$(OAPI_CODEGEN) -config gogeneratorspecs/$${m}_settings_type.yaml spec/$${m}_server.yaml && \
		$(OAPI_CODEGEN) -config gogeneratorspecs/$${m}_settings_server.yaml spec/$${m}_server.yaml && \
		$(OAPI_CODEGEN) -config gogeneratorspecs/$${m}_settings_client.yaml spec/$${m}_client.yaml; \
	done

build:
	@mkdir -p .bin
	@for m in $(MODULES); do \
		echo "==> Building $$m-server"; \
		cd $(CURDIR)/services/$$m && $(GO) build -o $(CURDIR)/.bin/$$m-server ./cmd/$$m-server || exit 1; \
	done

vet:
	@for m in $(MODULES); do \
		echo "==> go vet $$m"; \
		cd $(CURDIR)/services/$$m && $(GO) vet ./... || exit 1; \
	done

fmt:
	@for m in $(MODULES); do \
		cd $(CURDIR)/services/$$m && $(GO) fmt ./... || exit 1; \
	done

run-all: build
	@./scripts/run-local.sh

stop-all:
	@./scripts/stop-local.sh

demo:
	@./scripts/demo-workflow.sh

docker-up:
	docker compose -f deploy/docker-compose.yml up --build -d

docker-down:
	docker compose -f deploy/docker-compose.yml down

clean:
	rm -rf .bin .pids logs
