FROM golang:1.22.5-bullseye AS builder 

WORKDIR /app 

COPY go.mod go.sum ./
RUN go mod download 

COPY . . 

ENV GOCACHE=/tmp/go-build

RUN go build -o gobank .

FROM debian:bookworm-slim 

WORKDIR /app

COPY --from=builder /app/gobank /app/gobank

EXPOSE 8080

CMD ["/app/gobank"]