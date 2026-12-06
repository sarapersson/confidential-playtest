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

So far it holds a small Go service with a health check, packaged in a container image, a pipeline that
tests and scans every change, and the Terraform code and the job that deploy the service to AWS.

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

## Pipeline

Every pull request, every push to `main` and a run once a day go through the workflow in
[`.github/workflows/ci.yml`](.github/workflows/ci.yml), which can also be started by hand. The ruleset on
`main` requires the three jobs that test and scan, so a pull request with a failed job cannot be merged. A
fourth job deploys a push to `main` when the three have passed and deploy is switched on. GitHub turns the
daily run off after 60 days without activity in the repository.

| Check | It stops a change when |
| --- | --- |
| `gofmt`, `go vet`, `go fix -diff` | a file is not formatted, or one of the tools reports a problem |
| govulncheck | the code calls a function with a known vulnerability, in a dependency or in the Go standard library |
| golangci-lint | one of its linters reports a problem; gosec is one of them and looks for security problems in the code |
| `go test -race` | a test fails, or the race detector finds a data race |
| Starting the image | the container does not start, or `/healthz` does not answer with the commit the image is built from |
| Trivy on the image | the image has a HIGH or CRITICAL vulnerability that has a fix, or a secret that Trivy rates HIGH or CRITICAL |
| `terraform fmt`, `terraform validate` | a Terraform file is not formatted, or the configuration is not valid |
| Trivy on the Terraform code | a setting has a HIGH or CRITICAL finding, for example a registry where a tag can be moved to another image |

Three kinds of findings do not stop a change, and all are printed in the log of every run:

- a finding in the image below HIGH, or a vulnerability without a fix, which a separate Trivy step lists
- a known vulnerability that the code does not call, which govulncheck lists. Trivy still stops it if it
  is HIGH or CRITICAL, has a fix and is part of the image
- a finding in the Terraform code below HIGH, which a separate Trivy step lists

Nothing follows these up automatically. I read them in the run of each pull request, and a finding that
needs action becomes an issue.

The Trivy scan of the Terraform code does not review how much an IAM role is allowed to do: a role with
every permission passes it. I review the permissions by hand when they change, and test them with the AWS
policy simulator.

An exception to a Trivy check is a line in `.trivyignore`, with the reason as a comment above it. The file
has one exception today, for a finding in the Terraform code. The other checks have no exceptions: the code
or the dependency is changed instead.

The results are in the log of each run, and the summary of a run shows which commit the image was built
from and what `/healthz` answered. GitHub deletes runs and their logs after 90 days, so evidence is saved
as text under [`docs/evidence/`](docs/evidence/) and not as links to runs.

Secrets in the code are not searched by the workflow. GitHub's push protection stops the kinds of secrets
it recognizes when they are pushed.

The three jobs that test and scan can only read the repository and have no secrets. The deploy job has no
access to the repository. It runs in the `production` environment, which accepts only the `main` branch,
and logs in to AWS with a token that GitHub issues to the job, so no AWS key is stored. Every action is
pinned to a commit, and the tools the workflow downloads are pinned to a version.

## Deployment

A merge to `main` deploys the service to AWS. While it is deployed, it answers at
<https://co-e2cc7e9e91e045bdab77818c71861b63.ecs.eu-north-1.on.aws/healthz> with the commit it is built
from. [`docs/deployment.md`](docs/deployment.md) describes what runs where, how configuration and secrets
are supplied, how the deployment is set up, verified, rolled back and torn down, and what has not been
tested.

## Use of AI

I use AI agents for research, comparing alternatives, drafting plans, documentation and code, and
reviewing changes. I treat their output as proposals that I verify through review and tests: claims are
checked against primary sources such as official documentation, and changes are reviewed by a separate
AI agent and tested before I use them. The trade-offs, decisions and commits are my own.

## License

This repository has no open source license, and that is deliberate. The code is public for review and
as a portfolio, not for reuse: all rights are reserved, apart from viewing and forking on GitHub as
GitHub's Terms of Service allow.
