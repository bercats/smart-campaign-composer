.PHONY: up down reset logs test spec-lock verify-spec eval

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

# Human only, at the red commit: lock the new spec tests (docs/PLAN.md, TDD protocol). verify-spec
# runs first, so a locked test that changed is never locked again in its changed form. After an
# approved fix to a locked test, delete its line from spec-tests.lock by hand, then run this.
spec-lock: verify-spec
	find cmd internal -name '*_spec_test.go' | sort | xargs -r $(SHA256) > spec-tests.lock

# Fail if a locked spec test changed or is gone. An empty lock passes; a missing lock does not.
# Spec tests that are not in the lock yet are named, and do not fail the check.
verify-spec:
	@test -f spec-tests.lock || { echo "spec-tests.lock is missing"; exit 1; }
	test ! -s spec-tests.lock || $(SHA256) -c spec-tests.lock
	@find cmd internal -name '*_spec_test.go' | sort | while read -r f; do \
		cut -c67- spec-tests.lock | grep -qxF "$$f" || echo "not locked yet: $$f"; done

# verify-spec on the host, then Go unit and integration tests and Vitest in containers: the host
# needs Docker, make and a checksum tool. test-db is removed even when the Go tests fail.
test: verify-spec
	docker compose run --rm --build go-test; status=$$?; docker compose rm --stop --force test-db; exit $$status
	docker compose run --rm --build web-test

# Paid calls to the Claude API, never part of test: both calls on the briefs of cmd/eval/golden.json,
# on every model, with the results in docs/evals/. Needs ANTHROPIC_API_KEY, from the environment
# or from .env. ARGS are the flags of cmd/eval: make eval ARGS="-cases tr-example -repeats 1".
eval:
	docker compose run --rm --build eval go run ./cmd/eval $(ARGS)
