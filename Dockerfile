FROM golang:1.24.4-alpine AS builder

RUN apk add --no-cache git build-base bash

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /qna ./cmd/server


FROM alpine:3.18

RUN apk add --no-cache ca-certificates bash

COPY --from=builder /qna /qna

COPY --from=builder /go/bin/goose /usr/local/bin/goose

COPY migrations /migrations

WORKDIR /

CMD ["sh", "-c", "goose -dir /migrations postgres \"$DATABASE_DSN\" up && /qna"]
