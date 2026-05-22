FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.work go.work.sum ./
COPY api-gateway/ api-gateway/
COPY user-service/ user-service/
COPY order-service/ order-service/
COPY restaurant-service/ restaurant-service/
COPY payment-service/ payment-service/
WORKDIR /src/restaurant-service
RUN go build -o /bin/server ./cmd

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /bin/server /bin/server
EXPOSE 50052 2112
CMD ["/bin/server"]
