# Smart Campaign Composer

A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves, a worker sends through a queue to a mock provider, and a dashboard shows delivery live.

**Status: walking skeleton.** Every component runs and talks to the next, on fake logic: the audience is every seeded user and the copy is canned. The work order is in [docs/PLAN.md](docs/PLAN.md), the reasons are in [DECISIONS.md](DECISIONS.md).

## Run

```
docker compose up --build
```

Then open http://localhost:8080. It needs Docker only: no API key and no `.env`.

`make down` stops it. `make reset` also drops the database, so the next start seeds again.

## Test

```
make test
```

The tests run in containers, so the host needs only Docker, make and the checksum tool it already has (`shasum` or `sha256sum`).
