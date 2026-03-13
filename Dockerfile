FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git make

WORKDIR /build

COPY go.mod ./
COPY main.go ./
COPY internal/ ./internal/

RUN go mod tidy
RUN go mod download

ARG GOOS=linux
ARG GOARCH=amd64

RUN go build -o terraform-provider-iamidc .

FROM golang:1.25-alpine

WORKDIR /build

COPY --from=builder /build/terraform-provider-iamidc /usr/local/bin/
COPY go.mod ./
COPY go.sum ./
COPY main.go ./
COPY internal/ ./internal/

ENTRYPOINT []
