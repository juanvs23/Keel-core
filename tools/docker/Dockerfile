# A clean Linux for testing the installer: Debian slim, a non-root user, no
# agent harness installed, and the Keel-core binary built from this checkout.
# It is a test bench, not a product: rebuild it from scratch whenever you want,
# and throw it away.
#
#   bash tools/test-clean-env.sh
#
# Build context is the repository root.

FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/keel ./cmd/keel

FROM debian:bookworm-slim
# The repository as an installed package: read-only to the user, like a release.
COPY CORE_RULES.md /opt/keel-core/CORE_RULES.md
COPY components /opt/keel-core/components
COPY persona /opt/keel-core/persona
COPY live /opt/keel-core/live
COPY skills /opt/keel-core/skills
COPY --from=build /out/keel /usr/local/bin/keel
COPY tools/docker/scenario.sh /usr/local/bin/scenario.sh
RUN useradd --create-home --shell /bin/bash keel && chmod 0755 /usr/local/bin/scenario.sh
USER keel
WORKDIR /home/keel
ENV KEEL_ROOT=/opt/keel-core
CMD ["/usr/local/bin/scenario.sh"]
