# Build stage
FROM golang:1.23-alpine AS build

WORKDIR /src
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /user-svc .

# Runtime stage
FROM alpine:3.21

RUN apk add --no-cache ca-certificates curl

WORKDIR /app
COPY --from=build /user-svc /app/user-svc

EXPOSE 9001
ENV PORT=9001

ENTRYPOINT ["/app/user-svc"]
