FROM golang:1.25-alpine

# Install dependencies required for sqlite (CGO)
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

# Copy go mod files first (cache optimization)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o app ./cmd/main.go

# Expose app port
EXPOSE 8080

# Run
CMD ["./app"]
