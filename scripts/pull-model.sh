#!/usr/bin/env bash
# Pull the Ollama model after containers are up.
# Usage: ./scripts/pull-model.sh [model]

MODEL="${1:-qwen2.5:0.5b}"
CONTAINER=$(docker compose ps -q ollama 2>/dev/null | head -1)

if [ -z "$CONTAINER" ]; then
  echo "Error: ollama container is not running. Run 'docker compose up -d' first." >&2
  exit 1
fi

echo "Pulling model '$MODEL' inside ollama container…"
docker exec "$CONTAINER" ollama pull "$MODEL"
echo "Done."
