FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -mod=readonly -o /shoppe ./cmd/api

FROM alpine:3.23
WORKDIR /app
COPY --from=build /shoppe /usr/local/bin/shoppe
COPY internal/database/migrations/ ./internal/database/migrations/
COPY seeds/ ./seeds/
EXPOSE 8080
CMD ["shoppe"]
