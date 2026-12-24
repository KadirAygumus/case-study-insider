FROM golang:1.27-alpine AS build
WORKDIR /src
# Copied first so dependencies are downloaded again only when they change.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api

FROM alpine:3.23
RUN adduser -D app
USER app
COPY --from=build /out/api /usr/local/bin/api
EXPOSE 8080
CMD ["api"]
