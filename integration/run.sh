#!/bin/sh
# Runs the integration test in compose.yaml: builds the consumer from this
# repository, runs it against the published dummy producer, and exits with the
# checker's status. Used both locally and in CI.
#
# Environment: PRODUCER_IMAGE (default ghcr.io/dl-kahara/dl-specimen-dummy-producer:latest),
# TARGET_REQUESTS (default 200) and TIMEOUT_SECONDS (default 60).
set -eu

cd "$(dirname "$0")"

compose() { docker compose -f compose.yaml "$@"; }
trap 'compose down --volumes --remove-orphans --timeout 1 >/dev/null 2>&1' EXIT

# --exit-code-from stops every service when any of them exits, so a producer
# that gives up fails the test even before the checker notices.
if compose up --build --quiet-pull --exit-code-from checker; then
	echo "Integration test passed"
else
	status=$?
	echo "Integration test FAILED (exit status $status); see the logs above" >&2
	exit "$status"
fi
