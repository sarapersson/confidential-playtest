# Build stage: compiles the service to one static binary. Only that binary
# reaches the final image; the Go toolchain and the source code stay here.
FROM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build

WORKDIR /src

COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal

# VERSION is the git commit the image is built from. The build context has no
# .git directory, so the commit is passed in as a build argument.
ARG VERSION=dev

# CGO_ENABLED=0 gives a binary without a C library, which is what the final
# image needs. -trimpath leaves the local file paths out of the binary.
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=${VERSION}" -o /server ./cmd/server

# Final stage: a distroless image with no shell and no package manager.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

COPY --from=build /server /server

# The user "nonroot" of the base image, written as numbers so that the image
# can be checked for a non-root user without reading its /etc/passwd.
USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/server"]
