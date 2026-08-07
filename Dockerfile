FROM golang:alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -o /app .

FROM alpine:latest
RUN apk add --no-cache ca-certificates
WORKDIR /srv
COPY --from=build /app /srv/app
COPY messages.yaml repos.yaml /srv/
EXPOSE 8080
CMD ["/srv/app"]