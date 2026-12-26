FROM node:24-alpine AS web
WORKDIR /ui
COPY ui/package*.json ./
RUN npm ci --no-audit --no-fund
COPY ui/ ./
RUN npm run build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY examples/natural-scenes.json examples/natural-scenes.json
COPY --from=web /ui/src/presets.json ui/src/presets.json
COPY --from=web /ui/dist ui/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /dlight .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 dlight && mkdir /data && chown dlight /data
COPY --from=build /dlight /usr/local/bin/dlight
COPY LICENSE NOTICE.txt /usr/share/doc/dlight/
USER dlight
ENV XDG_CONFIG_HOME=/data
VOLUME ["/data"]
ENTRYPOINT ["dlight"]
CMD ["-listen", "0.0.0.0:8738"]
