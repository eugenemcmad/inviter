FROM golang:1.24-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/inviter-api ./cmd/inviter-api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/inviter-migrate ./cmd/inviter-migrate

FROM alpine:3.19
RUN apk add --no-cache ca-certificates wget
COPY --from=build /out/inviter-api /usr/local/bin/inviter-api
COPY --from=build /out/inviter-migrate /usr/local/bin/inviter-migrate
COPY scripts/docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh
EXPOSE 3000
ENTRYPOINT ["/docker-entrypoint.sh"]
