# Evidence for issue #4: the service and its container image

Collected on 2026-12-01 (CET) from `main` at commit `68cd327`, after pull request #11 was merged. Terminal
output is unedited apart from the carriage returns at the line ends of the HTTP headers, which are removed.
Lines starting with `# ` are headings added afterwards, with the command and its exit code; the lines `#0`
to `#14` in the build output are Docker's own. There is no workflow yet, since the pipeline comes with
issue #5, so every check here was run locally.

## Acceptance criteria

| Criterion | Test | Result | File |
| --- | --- | --- | --- |
| The Definition of Done asks for the latest stable release that is at least a week old, unless the release fixes a security vulnerability | The two sentences under Security, read on `main` | Present | [definition-of-done.md](https://github.com/sarapersson/confidential-playtest/blob/68cd327b988ab9b4f6e6b33a811ff28ba2facef1/docs/definition-of-done.md#L22-L24) |
| `GET /healthz` returns 200 and the version from the git commit | The image built with `VERSION=68cd327`, then `curl` against the container | 200 and `{"status":"ok","version":"68cd327"}` | [image.txt](image.txt), [container-run.txt](container-run.txt) |
| An unknown path returns 404 | `TestStatusCodes`, and `curl` on `/unknown` | The test passes, and the container answers 404 | [tests.txt](tests.txt), [container-run.txt](container-run.txt) |
| Port 8080, timeouts, and requests in flight finish on SIGTERM | `TestServeWaitsForARequestInFlight`, and `docker stop` on the container | The test passes; the log shows `listening` on port 8080 and `shutting down`, and the exit code is 0. The timeouts are set in [main.go](https://github.com/sarapersson/confidential-playtest/blob/68cd327b988ab9b4f6e6b33a811ff28ba2facef1/cmd/server/main.go#L82-L89) | [tests.txt](tests.txt), [container-run.txt](container-run.txt) |
| One JSON log entry per request on stdout, with method, path and status | `docker logs` after three requests | Three entries, one per request. `docker logs` shows stdout and stderr together; the log is written to stdout in [main.go](https://github.com/sarapersson/confidential-playtest/blob/68cd327b988ab9b4f6e6b33a811ff28ba2facef1/cmd/server/main.go#L44) | [container-run.txt](container-run.txt) |
| Tests pass, and the query string is not logged | `go test -race -count=1 -v ./...`, and a request with `?token=s3cret` | All tests pass; the entry has the path without the query string | [tests.txt](tests.txt), [container-run.txt](container-run.txt) |
| Several build stages, base images pinned by digest, non-root user, `.dockerignore` | `docker build`, `docker image inspect`, `docker top`, an attempt to start a shell, and a listing of the build context | Both stages are pinned by digest; `user=65532:65532`; the process runs as UID 65532; the image has no shell; the build context holds six files, `go.mod` and the Go source | [image.txt](image.txt), [container-run.txt](container-run.txt) |
| The service starts with `docker run` and answers on `/healthz` | `docker run` on a read-only file system, without capabilities, with the port on localhost only | Answers 200 | [container-run.txt](container-run.txt) |

The exit code is noted after each command. `go vet` and `go fix -diff` exit with 0 only when they have
nothing to report. `gofmt -l` exits with 0 even when it lists files, so there the empty output is what
shows that every file is formatted.

## Versions

Checked at the source, go.dev, Docker Hub and gcr.io, on 2026-12-01. All are at least a week old.

| What | Version | Date at the source |
| --- | --- | --- |
| Go | 1.27.4 | Released 2026-11-10 |
| Build stage image | `golang:1.27.4-alpine3.24` | Pushed 2026-11-16 |
| Final stage image | `gcr.io/distroless/static-debian13:nonroot` | Uploaded 2026-11-22 |

## Not covered here

The image is not scanned for vulnerabilities. That comes with the pipeline in issue #5.
