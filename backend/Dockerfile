# Build stage
FROM golang:1.25 AS build
WORKDIR /app

# Install openssl for certificate generation
RUN apt-get update && apt-get install -y openssl && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Generate self-signed certificate if it doesn't exist
RUN if [ ! -f cert.pem ] || [ ! -f key.pem ]; then \
      openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -sha256 -days 365 -nodes -subj '/CN=localhost' -addext "subjectAltName = DNS:localhost, DNS:api"; \
    fi

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

# Runtime stage
FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=build /bin/api /api
COPY --from=build --chown=nonroot:nonroot /app/cert.pem /cert.pem
COPY --from=build --chown=nonroot:nonroot /app/key.pem /key.pem
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]

