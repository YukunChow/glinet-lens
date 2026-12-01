# syntax=docker/dockerfile:1

# ---- Frontend ----
FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

# ---- Backend (pure Go SQLite, no CGO) ----
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/glinet-lens ./cmd/glinet-lens

# ---- Runtime ----
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -H -u 10001 lens \
 && mkdir -p /data && chown lens:lens /data
COPY --from=build /out/glinet-lens /usr/local/bin/glinet-lens
USER lens
VOLUME ["/data"]
EXPOSE 8090
ENTRYPOINT ["glinet-lens"]
CMD ["--listen", ":8090", "--db", "/data/glinet-lens.db"]
