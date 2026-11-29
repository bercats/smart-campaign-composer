.PHONY: up down reset logs test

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

# Go unit and integration tests, then Vitest, in containers: the host needs only Docker and make.
# test-db is removed even when the Go tests fail.
test:
	docker compose run --rm --build go-test; status=$$?; docker compose rm --stop --force test-db; exit $$status
	docker compose run --rm --build web-test
