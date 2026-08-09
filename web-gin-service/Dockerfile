FROM golang:alpine AS builder
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /build
COPY web-gin-service/ ./web-gin-service/
COPY logic-grpc-service/ ./logic-grpc-service/
WORKDIR /build/web-gin-service
RUN go env && CGO_ENABLED=0 go build -v -o /app/server ./cmd/

FROM alpine:latest
COPY --from=builder /app/server /server
EXPOSE 8080
CMD ["/server"]
