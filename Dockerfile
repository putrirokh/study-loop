# Build stage
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /bin/study-loop .

# Run stage
FROM alpine:3.20
RUN adduser -D -u 10001 app
COPY --from=build /bin/study-loop /app/study-loop
WORKDIR /app
USER app
EXPOSE 8080
ENTRYPOINT ["/app/study-loop"]
