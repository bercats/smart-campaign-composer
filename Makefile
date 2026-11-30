.PHONY: up down reset logs test spec-lock verify-spec

# Build and start everything. The app is on http://localhost:8080.
up:
	docker compose up --build

# Stop.
down:
	docker compose down

# Stop and drop the database volume. The next up seeds again.
reset:
	docker compose down --volumes

# Follow all services.
logs:
	docker compose logs --follow

# The checksum tool, on the host: shasum ships with macOS, sha256sum with every Linux. Both
# write and check the same lines. Not in a container: a bind mount can serve a stale copy of
# a file that has just changed, and the check would pass on it.
SHA256 := $(shell command -v shasum >/dev/null 2>&1 && echo shasum -a 256 || echo sha256sum)

# Human only, at the red commit: record the checksum of every spec test (docs/PLAN.md, TDD protocol).
spec-lock:
	find cmd internal -name '*_spec_test.go' | sort | xargs -r $(SHA256) > spec-tests.lock

# Fail if a locked spec test changed or is gone. An empty lock passes; a missing lock does not.
verify-spec:
	@test -f spec-tests.lock || { echo "spec-tests.lock is missing"; exit 1; }
	test ! -s spec-tests.lock || $(SHA256) -c spec-tests.lock

# verify-spec on the host, then Go unit and integration tests and Vitest in containers: the host
# needs Docker, make and a checksum tool. test-db is removed even when the Go tests fail.
test: verify-spec
	docker compose run --rm --build go-test; status=$$?; docker compose rm --stop --force test-db; exit $$status
	docker compose run --rm --build web-test
