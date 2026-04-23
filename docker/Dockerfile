# Single image: run SQL migrations then server (like Alembic in entrypoint). Bakes docker/.env at /deploy/compose.env (CI: sync from config.ini before build).
FROM docker.io/library/golang:1.22-alpine AS build
RUN apk add --no-cache ca-certificates git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dbmigrate ./cmd/migrate

FROM docker.io/library/alpine:3.20
RUN apk add --no-cache ca-certificates
RUN adduser -D -H -h /app -u 65532 appuser
WORKDIR /app
COPY --from=build /out/server /app/server
COPY --from=build /out/dbmigrate /app/dbmigrate
RUN chmod 755 /app/server /app/dbmigrate
COPY --from=build /src/migrations /app/migrations
COPY --from=build /src/config.ini /app/config.ini
COPY docker/.env /deploy/compose.env
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod 755 /entrypoint.sh && chmod 644 /deploy/compose.env && chown -R appuser:appuser /app /deploy
USER appuser:appuser
ENV MIGRATIONS_PATH=/app/migrations
EXPOSE 8000
ENTRYPOINT ["/entrypoint.sh"]
