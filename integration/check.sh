#!/bin/sh
# Checks that the dummy producer and consumer work together. Runs in busybox,
# as the checker service of compose.yaml.
#
# The producer verifies that every response is the raw SHA256 of its payload,
# and exits on the first failure (no connection, timeout or wrong checksum).
# So a producer that is still running after TARGET_REQUESTS requests has had
# every one of them answered correctly by the consumer.
set -eu

CONSUMER=${CONSUMER:-http://consumer:9108}
PRODUCER=${PRODUCER:-http://producer:9108}
TARGET_REQUESTS=${TARGET_REQUESTS:-200}
TIMEOUT_SECONDS=${TIMEOUT_SECONDS:-60}

log() { echo "check: $*"; }
fail() {
	echo "check: FAIL: $*" >&2
	exit 1
}

# wait_for URL polls URL until it responds.
wait_for() {
	waited=0
	until wget -q -O /dev/null -T 2 "$1" 2>/dev/null; do
		waited=$((waited + 1))
		[ "$waited" -lt "$TIMEOUT_SECONDS" ] || fail "$1 did not respond within ${TIMEOUT_SECONDS}s"
		sleep 1
	done
}

# metric BASE_URL NAME prints the value of the unlabelled metric NAME.
metric() {
	wget -q -O - -T 2 "$1/metrics" | awk -v name="$2" '$1 == name { print $2; found = 1 } END { exit !found }'
}

# ge A B succeeds if A >= B. Prometheus may print values like 1.5e+06.
ge() { awk -v a="$1" -v b="$2" 'BEGIN { exit !(a + 0 >= b + 0) }'; }

# gt A B succeeds if A > B.
gt() { awk -v a="$1" -v b="$2" 'BEGIN { exit !(a + 0 > b + 0) }'; }

log "waiting for the consumer"
wait_for "$CONSUMER/healthz"
touch /tmp/consumer-ready # lets the producer start; see compose.yaml

log "waiting for the producer"
wait_for "$PRODUCER/healthz"

log "waiting for $TARGET_REQUESTS requests"
waited=0
while :; do
	produced=$(metric "$PRODUCER" datalounges_producer_requests_total) ||
		fail "producer metrics unavailable; it exits when the consumer fails it, see its logs"
	ge "$produced" "$TARGET_REQUESTS" && break
	waited=$((waited + 1))
	[ "$waited" -lt "$TIMEOUT_SECONDS" ] || fail "only $produced requests in ${TIMEOUT_SECONDS}s"
	sleep 1
done

# The producer counts a request before verifying its checksum, so give it a
# moment, then check that it is still running and still making progress.
sleep 2
produced_requests=$(metric "$PRODUCER" datalounges_producer_requests_total) ||
	fail "producer stopped after $produced requests; see its logs"
produced_bytes=$(metric "$PRODUCER" datalounges_producer_bytes_total) || fail "no producer bytes metric"
gt "$produced_requests" "$produced" || fail "producer stalled at $produced requests"

# Sampled after the producer, so the consumer must have counted at least as
# much: it counts each request before answering it.
consumed_requests=$(metric "$CONSUMER" datalounges_consumer_requests_total) || fail "no consumer requests metric"
consumed_bytes=$(metric "$CONSUMER" datalounges_consumer_bytes_total) || fail "no consumer bytes metric"
ge "$consumed_requests" "$produced_requests" ||
	fail "consumer counted $consumed_requests requests, producer $produced_requests"
ge "$consumed_bytes" "$produced_bytes" ||
	fail "consumer counted $consumed_bytes bytes, producer $produced_bytes"

log "OK: producer $produced_requests requests / $produced_bytes bytes, consumer $consumed_requests requests / $consumed_bytes bytes, all checksums verified"
