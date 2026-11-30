# Confidential Playtest

A closed feedback community for confidential playtests.

Final project for part 3 of the DevSecOps with Security Specialization course (Swedish higher vocational
education, YH) at NBI/Handelsakademin.

The assignment, *DevSecOps and Virtualized Infrastructure*, asks for a social application, or one with
comparable challenges in protecting user content and personal data, that is deployed, verified and
prepared for secure operation. It covers seven areas: threat modeling, security controls, containers,
CI/CD with security gates, cloud deployment, logging and monitoring, and incident handling.

## Status

Under construction. The repository is built step by step, and this README grows with it.

So far it holds a small Go service with a health check, packaged in a container image. Nothing is
deployed yet.

## Run and verify locally

You need Go 1.27.4 or later and Docker.

Run the tests:

```sh
go test ./...
```

Build the image with the git commit as its version. Then start it with a read-only file system, without
Linux capabilities and without a way to gain new privileges. The port is published on this machine only:

```sh
docker build --build-arg VERSION=$(git rev-parse --short HEAD) -t confidential-playtest:local .
docker run --rm -p 127.0.0.1:8080:8080 --read-only --cap-drop=ALL --security-opt=no-new-privileges \
  confidential-playtest:local
```

Check that the service answers with the version it is built from:

```sh
curl localhost:8080/healthz
```

```json
{"status":"ok","version":"<commit>"}
```

The service listens on the port in the environment variable `PORT`, or on 8080 if it is not set. It writes
its log as JSON to standard output, one entry per request, and shuts down gracefully on Ctrl+C or
`docker stop`.

## Use of AI

I use AI agents for research, comparing alternatives, drafting plans, documentation and code, and
reviewing changes. I treat their output as proposals that I verify through review and tests: claims are
checked against primary sources such as official documentation, and changes are reviewed by a separate
AI agent and tested before I use them. The trade-offs, decisions and commits are my own.

## License

This repository has no open source license, and that is deliberate. The code is public for review and
as a portfolio, not for reuse: all rights are reserved, apart from viewing and forking on GitHub as
GitHub's Terms of Service allow.
