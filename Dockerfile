# Stage 1: Generate the static site
FROM golang:1.27-alpine AS builder
WORKDIR /app

# Copy go module files first for dependency caching
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go tool templ generate && go run ./cmd/generator

##

# Stage 2: Serve the generated site with nginx
FROM nginx/nginx-unprivileged:alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/gen /usr/share/nginx/html

EXPOSE 8080
