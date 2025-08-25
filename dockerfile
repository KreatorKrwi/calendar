FROM golang:1.25 as builder

WORKDIR /app

COPY . .

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o calendar .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/calendar .
COPY --from=builder /app/.env ./

EXPOSE 8080

CMD ["./calendar"]