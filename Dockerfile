# Production image: built web app plus the Go server. See docs/DEPLOY.md.
FROM node:22-alpine AS web
RUN npm install -g pnpm@12.4.1
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /server ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
	&& adduser -D -H -u 10001 app \
	&& mkdir -p /data/media && chown app /data/media
COPY --from=server /server /usr/local/bin/server
COPY --from=web /src/web/dist /app/web
USER app
ENV ADDR=0.0.0.0:8090 WEB_DIR=/app/web MEDIA_DIR=/data/media
EXPOSE 8090
CMD ["server"]
