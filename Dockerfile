FROM golang:1.25-alpine AS build

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/subscription-api ./cmd/api

FROM alpine:3.22

WORKDIR /app
COPY --from=build /bin/subscription-api /bin/subscription-api
COPY docs ./docs

EXPOSE 8080
CMD ["/bin/subscription-api"]
