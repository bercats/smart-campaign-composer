# One image holds the four Go binaries. Each Compose service picks its own with `command`.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/...

FROM alpine:3.24
COPY --from=build /out/ /usr/local/bin/
USER nobody
