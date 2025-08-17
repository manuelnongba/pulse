.PHONY: up down build-api build-agent run-agent

up:
	docker compose up --build -d

build-api:
	docker build -t telemetry-ingest:local ./ingestion_api

build-agent:
	docker build -t telemetry-agent:local ./agents/linux_agent

run-agent:
	docker run --rm -e API_URL=http://host.docker.internal:8080 telemetry-agent:local

down:
	docker compose down -v
