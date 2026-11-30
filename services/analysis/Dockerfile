FROM golang:1.27 AS builder

WORKDIR app

COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /bin/app .

FROM debian:trixie-slim
COPY --from=builder /bin/app /bin/app
ENV STORAGE_DIR=/app/artifacts

ENTRYPOINT ["/bin/app"]
