# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY main.go ./

RUN go mod init server && \
    go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -o server main.go

# Final stage
FROM gcr.io/distroless/static-debian12

LABEL org.opencontainers.image.title="scc-server"
LABEL org.opencontainers.image.description="HTTP server for analyzing code statistics from zip files using SCC"
LABEL org.opencontainers.image.ref.name="scc-server"

ARG PORT=8080
COPY --from=builder /app/server /server

EXPOSE ${PORT}
ENV PORT=${PORT}
ENTRYPOINT ["/server"]
