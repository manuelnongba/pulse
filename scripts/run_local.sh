#!/usr/bin/env bash
set -e
echo 'Starting local stack...'
docker-compose up --build -d
