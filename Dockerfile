# ---- Builder Stage ----
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# This command correctly builds the entire package located at ./cmd/app
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/app

# ---- Runtime Stage ----
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/server .

# Copy the static documentation files into the image
COPY ./docs /app/docs

EXPOSE 8080
ENTRYPOINT ["/app/server"]

