# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/orb ./cmd/orb

FROM alpine:3.20
RUN apk update
COPY --from=build /out/orb /usr/local/bin/orb
ENTRYPOINT ["orb"]
CMD ["help"]
