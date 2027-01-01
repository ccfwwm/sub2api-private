#!/usr/bin/env bash
# Run only on a disposable GitHub runner, for both publication and recovery.
set -Eeuo pipefail
[[ "${GITHUB_ACTIONS:-}" == true && "${RUNNER_ENVIRONMENT:-}" == github-hosted ]]
[[ "$TAG" =~ ^v(0|[1-9][0-9]*)\.[0-9]+\.[0-9]+$ ]]
[[ "$DIGEST" =~ ^sha256:[0-9a-f]{64}$ && "$DOCS_DIGEST" =~ ^sha256:[0-9a-f]{64}$ ]]
app="ghcr.io/ccfwwm/sub2api-private@$DIGEST"
docs="ghcr.io/ccfwwm/sub2api-private-docs@$DOCS_DIGEST"
root=$(dirname "$0")

gh api repos/ccfwwm/sub2api-private --jq '.private' | grep -qx false
# Prove both immutable digests are public before starting either image.
docker logout ghcr.io
docker pull "$app"
docker pull "$docs"
test "$(docker image inspect "$app" --format '{{index .Config.Labels "org.opencontainers.image.revision"}}')" = "$(git rev-parse HEAD)"
test "$(docker image inspect "$app" --format '{{index .Config.Labels "org.opencontainers.image.version"}}')" = "$TAG"
docker image inspect "$docs" > docs-image-inspect.json

python3 "$root/smoke_image.py" --image "$app" --version "$TAG"
container=$(docker run -d "$docs")
trap 'docker rm -f "$container" >/dev/null 2>&1 || true' EXIT
for attempt in {1..30}; do
  if docker run --rm --network "container:$container" curlimages/curl:8.12.1 -fsS http://127.0.0.1:8080/health; then
    break
  fi
  if [ "$attempt" = 30 ]; then echo 'Documentation health check failed' >&2; exit 1; fi
  sleep 2
done

# Share the vulnerability database within this job; both digests are scanned.
for ref in "$app" "$docs"; do
  docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
    -v "$RUNNER_TEMP/trivy:/root/.cache/trivy" aquasec/trivy:0.77.0 \
    image --scanners vuln --severity CRITICAL --exit-code 1 "$ref"
done
