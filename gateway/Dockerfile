# Build stage
FROM golang:1.23-alpine AS build

WORKDIR /src
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /gateway .

# Runtime stage
FROM alpine:3.21

RUN apk add --no-cache ca-certificates curl

WORKDIR /app
COPY --from=build /gateway /app/gateway

EXPOSE 8080
ENV PORT=8080

ENTRYPOINT ["/app/gateway"]
