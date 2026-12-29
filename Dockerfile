# ---- build stage ----
FROM golang:1.26-alpine AS build
WORKDIR /src

RUN apk add --no-cache git

# Cache module downloads separately from source changes
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Pin templ to the exact version this module was built against
RUN go install github.com/a-h/templ/cmd/templ@v0.3.977
RUN templ generate
RUN CGO_ENABLED=0 go build -trimpath -o /out/app ./cmd/api

# ---- runtime stage ----
FROM alpine:3.21
# postgresql17-client provides pg_dump, used by the nightly backup job.
# pg_dump must be the same major version as the host's Postgres (17), or newer:
# an older pg_dump refuses a newer server. Bump this with the server.
RUN apk add --no-cache ca-certificates tzdata postgresql17-client \
    && adduser -D -H appuser
WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=build /src/internal/blog/entries ./internal/blog/entries
USER appuser

ENTRYPOINT ["./app"]
