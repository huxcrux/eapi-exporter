BINARY := eapi-exporter
IMAGE ?= ghcr.io/huxcrux/eapi-exporter:latest
CONTAINER ?= ghcr
PORT ?= 9200
CONTAINER_ENGINE ?= $(shell if command -v docker >/dev/null 2>&1; then echo docker; elif command -v podman >/dev/null 2>&1; then echo podman; fi)

.PHONY: help run clean docker-build docker-run ensure-container-engine

help:
	@echo "Available targets:"
	@echo "  make run          Run exporter locally (go run .)"
	@echo "  make clean        Remove local binary"
	@echo "  make docker-build Build container image ($(IMAGE))"
	@echo "  make docker-run   Run container ($(CONTAINER))"
	@echo "Container engine (auto): $(CONTAINER_ENGINE)"

run:
	go run .

clean:
	rm -f $(BINARY)

ensure-container-engine:
	@if [ -z "$(CONTAINER_ENGINE)" ]; then \
		echo "error: neither docker nor podman is installed"; \
		exit 1; \
	fi

docker-build: ensure-container-engine
	$(CONTAINER_ENGINE) build -t $(IMAGE) .

docker-run: ensure-container-engine
	$(CONTAINER_ENGINE) run --rm --name $(CONTAINER) \
		-p $(PORT):9200 \
		-v $(PWD)/config.yaml:/etc/eapi-exporter/config.yaml:ro \
		$(IMAGE)
