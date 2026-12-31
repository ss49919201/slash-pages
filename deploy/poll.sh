#!/usr/bin/env bash
# Polls the registry and redeploys the container when the image changes.
# Versions are image IDs, kept only in this process's memory.
set -uo pipefail

IMAGE=${IMAGE:-ghcr.io/ss49919201/slash-pages:latest}
CONTAINER=${CONTAINER:-slash-pages}
ENV_FILE=${ENV_FILE:-/etc/slash-pages/app.env}
HEALTH_URL=${HEALTH_URL:-http://127.0.0.1:8080/}
INTERVAL=${INTERVAL:-300}
# Pulling a new image can delete the old one, so this local tag keeps it for rollback.
ROLLBACK_TAG=$CONTAINER:deployed

deployed="" # image ID that is running
failed=""   # image ID that did not start, so it is not tried again

start() {
  docker rm -f "$CONTAINER" >/dev/null 2>&1
  # Host networking lets the app reach MySQL on 127.0.0.1.
  docker run -d --name "$CONTAINER" --restart unless-stopped \
    --network host --env-file "$ENV_FILE" \
    --log-opt max-size=10m --log-opt max-file=3 \
    "$1" >/dev/null || return 1

  for _ in {1..15}; do
    sleep 1
    curl -fsS -o /dev/null --max-time 2 "$HEALTH_URL" 2>/dev/null && return 0
  done
  docker logs --tail 20 "$CONTAINER"
  return 1
}

poll() {
  local latest
  docker pull -q "$IMAGE" >/dev/null || return
  latest=$(docker image inspect -f '{{.Id}}' "$IMAGE") || return
  [[ $latest == "$deployed" || $latest == "$failed" ]] && return

  echo "deploying $latest"
  if start "$latest"; then
    deployed=$latest
    failed=""
    docker tag "$latest" "$ROLLBACK_TAG"
    echo "deployed $latest"
    docker image prune -f \
      --filter "label=org.opencontainers.image.source=https://github.com/ss49919201/slash-pages" >/dev/null
    return
  fi

  failed=$latest
  echo "failed to deploy $latest"
  if [[ -n $deployed ]]; then
    echo "rolling back to $deployed"
    start "$ROLLBACK_TAG" || echo "rollback failed"
  fi
}

# The memory is empty after a restart, so read the version back from the container.
if [[ $(docker inspect -f '{{.State.Running}}' "$CONTAINER" 2>/dev/null) == true ]]; then
  deployed=$(docker inspect -f '{{.Image}}' "$CONTAINER")
  echo "already running $deployed"
fi

while true; do
  poll
  sleep "$INTERVAL"
done
