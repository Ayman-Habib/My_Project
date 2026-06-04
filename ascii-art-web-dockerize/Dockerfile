FROM golang:1.24-alpine AS builder



WORKDIR /app


COPY . .

LABEL maintainer="aymanhabib369@gmail.com"
LABEL project="asciiweb"
LABEL version="1.0"

RUN go mod tidy


RUN go build -o server main.go

FROM alpine:latest
WORKDIR /app

COPY --from=builder /app .
COPY static ./static

EXPOSE 8080

CMD ["./server"]
