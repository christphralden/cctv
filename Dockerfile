FROM node:26-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /cctv .

FROM alpine:3.23
RUN adduser -D -u 10001 app
WORKDIR /app
COPY --from=server /cctv /app/cctv
COPY --from=web /web/dist /app/web
USER app
ENV CONFIG_PATH=/app/config.yaml WEB_DIR=/app/web
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s CMD ["/app/cctv", "healthcheck"]
ENTRYPOINT ["/app/cctv"]
