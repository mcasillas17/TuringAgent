# The -bookworm suffix must track the runtime stage's debian:bookworm-slim:
# this build is CGO and links the builder's glibc, so a newer-distro builder
# (trixie) produces a binary the runtime image cannot load. Enforced by
# TestContainerGoBuildersMatchTheirRuntimeDistroAndModuleFloor.
FROM golang:1.27-bookworm AS build
ARG GOFLAGS=-tags=sqlite_fts5,libsqlite3
WORKDIR /src
RUN apt-get update \
    && apt-get install -y --no-install-recommends gcc libc6-dev make curl ca-certificates libssl-dev \
    && rm -rf /var/lib/apt/lists/*
COPY tools/sqlcipher/build.sh /tmp/build-sqlcipher.sh
RUN bash /tmp/build-sqlcipher.sh /usr/local && rm -f /tmp/build-sqlcipher.sh && ldconfig
COPY go.mod go.sum ./
RUN go mod download
COPY gen ./gen
COPY turing-backend ./turing-backend
RUN CGO_ENABLED=1 CGO_CFLAGS="-I/usr/local/include" CGO_LDFLAGS="-L/usr/local/lib -Wl,-rpath,/usr/local/lib" \
    go build $GOFLAGS -o /out/turing-orchestrator-go ./turing-backend/orchestrator-go/cmd/server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libssl3 && rm -rf /var/lib/apt/lists/*
COPY --from=build /usr/local/lib/libsqlite3.so* /usr/local/lib/
RUN ldconfig
WORKDIR /app
RUN groupadd --gid 1000 turing-orchestrator \
    && useradd --uid 1000 --gid 1000 --no-create-home --home-dir /app --shell /usr/sbin/nologin turing-orchestrator \
    && install -d -o turing-orchestrator -g turing-orchestrator -m 0700 /app/data
COPY --from=build /out/turing-orchestrator-go /app/turing-orchestrator-go
EXPOSE 3000 3001
USER turing-orchestrator:turing-orchestrator
# The check subcommands this binary knows (servicecmd). The turing host command
# reads this label before running a check: an image without it predates
# check-config, and its binary would ignore the argument and start a second
# orchestrator on the live database. A test in cmd/server keeps it exact.
LABEL org.turing.checks="config,database,backup,restore,export"
ENTRYPOINT ["/app/turing-orchestrator-go"]
