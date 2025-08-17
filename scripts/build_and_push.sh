#!/usr/bin/env bash
set -e
echo "Building ingestion_api image..."
docker build -t telemetry-ingest:latest ./ingestion_api
echo "Building agent image..."
docker build -t telemetry-agent:latest ./agents/linux_agent
echo "Done building images (pushing commented out by default)."

