# syntax=docker/dockerfile:1

# --- build -----------------------------------------------------------------
FROM golang:1.27-trixie AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/cps ./cmd/cps

# --- runtime ---------------------------------------------------------------
FROM debian:trixie-slim

# chromium: the scraper loads Colruyt's cookies with a headless browser (go-rod
# finds it on the PATH). imagemagick: cuts out the product photos. curl: for the
# container healthcheck.
RUN apt-get update \
 && apt-get install -y --no-install-recommends chromium ca-certificates curl fonts-liberation imagemagick \
 && rm -rf /var/lib/apt/lists/*

RUN useradd --create-home --shell /usr/sbin/nologin app
COPY --from=build /out/cps /usr/local/bin/cps

USER app
WORKDIR /home/app
EXPOSE 8080

ENTRYPOINT ["cps"]
CMD ["serve"]
