FROM golang:1.24-alpine AS builder
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /app
COPY . .
RUN go build -o bubble main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bubble .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
COPY --from=builder /app/conf ./conf
EXPOSE 9000
CMD ["./bubble"]
