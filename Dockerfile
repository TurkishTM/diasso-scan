# ghcr.io/diasso-dev/diasso-scan, built by the release workflow from the release
# binaries (bin/linux_amd64/diasso-scan, bin/linux_arm64/diasso-scan), not from source.
#   docker run --rm -u "$(id -u):$(id -g)" -v "$PWD:/src" ghcr.io/diasso-dev/diasso-scan .
# Reports go to /src/diasso-scan, which is ./diasso-scan on the host.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG TARGETARCH
LABEL org.opencontainers.image.source="https://github.com/diasso-dev/diasso-scan" \
      org.opencontainers.image.description="Lists the AI vendors and models a codebase calls, with the file and line for each" \
      org.opencontainers.image.licenses="MIT"
COPY bin/linux_${TARGETARCH}/diasso-scan /usr/local/bin/diasso-scan
WORKDIR /src
ENTRYPOINT ["diasso-scan"]
