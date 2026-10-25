FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/everpair ./cmd/server

FROM alpine:3.20
RUN adduser -D -u 10001 app && mkdir -p /data/uploads && chown -R app /data
COPY --from=build /out/everpair /usr/local/bin/everpair
USER app
ENV PORT=8081 UPLOAD_DIR=/data/uploads
EXPOSE 8081
HEALTHCHECK --interval=10s --timeout=3s --retries=5 CMD wget -qO- http://127.0.0.1:8081/api/health || exit 1
ENTRYPOINT ["everpair"]
