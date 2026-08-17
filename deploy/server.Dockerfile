FROM golang:1.24-alpine AS compiler
WORKDIR /source
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dispatch-api ./cmd/server

FROM alpine:3.21
RUN addgroup -S dispatch && adduser -S -G dispatch dispatch
COPY --from=compiler /out/dispatch-api /usr/local/bin/dispatch-api
USER dispatch
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/dispatch-api"]
