FROM --platform=$BUILDPLATFORM mirror.gcr.io/library/golang:1.27-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build -ldflags "-s -w -X main.version=${VERSION}" -o /out/cnpg-plugin-pgdump .

FROM mirror.gcr.io/library/postgres:19-alpine AS postgres14
FROM mirror.gcr.io/library/postgres:19-alpine AS postgres15
FROM mirror.gcr.io/library/postgres:19-alpine AS postgres16
FROM mirror.gcr.io/library/postgres:19-alpine AS postgres17

FROM mirror.gcr.io/library/postgres:19-alpine

LABEL org.opencontainers.image.source = "https://github.com/odit-services/cnpg-plugin-pgdump"

# Harden the postgres base: drop gosu (unused here, ships with outdated Go stdlib)
# and pull in the latest alpine security fixes.
RUN rm -f /usr/local/bin/gosu \
    && apk upgrade --no-cache

COPY --from=builder /out/cnpg-plugin-pgdump /usr/local/bin/cnpg-plugin-pgdump
COPY --from=postgres14 /usr/local/bin/pg_dump /usr/local/bin/pg_dump-14
COPY --from=postgres15 /usr/local/bin/pg_dump /usr/local/bin/pg_dump-15
COPY --from=postgres16 /usr/local/bin/pg_dump /usr/local/bin/pg_dump-16
COPY --from=postgres17 /usr/local/bin/pg_dump /usr/local/bin/pg_dump-17
RUN ln -s /usr/local/bin/pg_dump /usr/local/bin/pg_dump-18 \
    && pg_dump-14 --version \
    && pg_dump-15 --version \
    && pg_dump-16 --version \
    && pg_dump-17 --version \
    && pg_dump-18 --version
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/cnpg-plugin-pgdump"]
CMD ["plugin"]
