# Deployment

The service runs in AWS, on Amazon ECS Express Mode in `eu-north-1`. A merge to `main` deploys it: the
deploy job in [`.github/workflows/ci.yml`](../.github/workflows/ci.yml) pushes the image that the same run
built and scanned, updates the service and checks that it answers with the new commit.

While the service is deployed, it is reached at
<https://co-e2cc7e9e91e045bdab77818c71861b63.ecs.eu-north-1.on.aws/healthz>. It answers with its status and
the commit it is built from, and with 404 on every other path. AWS chose the address when the service was
created, so a service that is deleted and created again may get another one.

This document describes what runs where, how configuration and secrets are supplied, how the deployment is
set up from an empty account, how a deploy is verified and rolled back, and how it is torn down. The last
section lists what had not been tested when this was written, on 2026-12-06. The evidence for the first
deployment is in [`docs/evidence/issue-06`](evidence/issue-06/).

## What runs where

**The region.** `eu-north-1` (Stockholm) is an EU region where Express Mode is available, and it is the
only region the AWS account is allowed to use.

**Why Express Mode.** Express Mode is ECS on Fargate with the surrounding parts created for you: a load
balancer with an HTTPS listener and a certificate, security groups, scaling and an HTTPS address, without a
domain of my own. Everything it creates is an ordinary resource in the account that can be read. The price
is less control: Express Mode sets the deployment strategy, and it writes the task definition unless one is
supplied. The deploy action has no input for one in the version used here, so the task definition does not
set the container restrictions that the image is run with locally (see below).

**What ECS does as the orchestrator.** ECS keeps one task of the service running and starts a new one if
the task stops. The load balancer asks `/healthz` and sends traffic only to a task that answers. On a
deploy, ECS starts a task with the new image, moves traffic to it in two steps with a wait after each (the
strategy is `CANARY`), and then stops the old task with SIGTERM. The service is set to go back to the old
version by itself if the new task does not become healthy or the alarm on 4xx and 5xx responses fires.

**Who is responsible for what.** AWS runs the hosts, their operating system and the container runtime
(Fargate), and the load balancer with its certificate. This project is responsible for the image and
everything in it, the IAM roles and what they allow, the network the service runs in, the pipeline that
decides what is deployed, the configuration of the service, and for reading the logs and acting on them.

**How it differs from running the container locally.**

| | Locally, as in the [README](../README.md#run-and-verify-locally) | In AWS |
| --- | --- | --- |
| Reached through | `localhost:8080`, HTTP | the load balancer, HTTPS only |
| File system and capabilities | read-only, all capabilities dropped, no new privileges | not set in the task definition that Express Mode writes |
| User | not root, set in the image | the same, from the image |
| Health check | by hand, with `curl` | by the load balancer, on `/healthz` |
| Logs | standard output in the terminal | the same stream, sent to the log group `/ecs/confidential-playtest`, kept for 30 days |
| Access to AWS | none | none: the task has no task role |

**The network.** No network is given to Express Mode, so it puts the task in a public subnet of the default
VPC, with a public IP address. The security group of the task accepts traffic on port 8080 only from the
security group of the load balancer, so the task cannot be reached directly from the internet. The security
group of the load balancer is open on ports 80 and 443, but only 443 has a listener. This is accepted for
now, because the service has no data store. A VPC of its own with private subnets is the next step when a
database is added.

## Configuration and secrets

| | Configuration | Secrets |
| --- | --- | --- |
| Locally | `PORT` in the environment, 8080 if it is not set. The version is the build argument `VERSION` | none |
| In the pipeline | The repository variable `DEPLOY_ENABLED` turns the deploy job on. Region, service name, port, CPU and memory are written in the workflow | The three jobs that test and scan have none. The deploy job has one, `AWS_DEPLOY_ROLE_ARN`, in the `production` environment. It names a role and is not a key |
| In AWS | No environment variables are set for the container. It listens on 8080, which the deploy job gives to ECS as the container port | none |

No AWS key is stored anywhere. The deploy job asks GitHub for a token that says which repository and
environment the job runs in, and AWS exchanges it for credentials that are valid for one hour. The role
trusts only a job in the `production` environment of this repository, and that environment accepts only
the `main` branch. This was tried on 2026-12-06 in
[pull request #18](https://github.com/sarapersson/confidential-playtest/pull/18): a job that asked for the
environment from a pull request was refused by GitHub before it started.

One thing in the public log is not private: the login step prints the unique ID of the role, and the
account ID can be worked out from it. The [evidence](evidence/issue-06/README.md#the-role-id-in-the-log)
describes why that is accepted.

## Setting it up from an empty account

Terraform is applied from a developer's machine with short-lived credentials from AWS IAM Identity Center
(`aws sso login`), never by the pipeline. The role that the pipeline uses can push the image and deploy the
service, and nothing else. The commands in each step are run from the root of the repository.

1. **The state bucket.** The configuration in [`infra/bootstrap`](../infra/bootstrap/) creates the S3
   bucket for the Terraform state, with versioning, encryption, blocked public access and a policy that
   denies requests without TLS. Its own state is a local file, because the bucket does not exist before it
   has run.

   ```sh
   terraform -chdir=infra/bootstrap init
   terraform -chdir=infra/bootstrap plan -out=bootstrap.tfplan
   terraform -chdir=infra/bootstrap apply bootstrap.tfplan
   ```

2. **The resources.** The configuration in [`infra`](../infra/) keeps its state in that bucket and locks
   it with `use_lockfile`. It creates the ECR repository, the log group, the two roles that Express Mode
   needs, the service-linked role for ECS, the OIDC provider for GitHub and the role for the deploy job.

   ```sh
   terraform -chdir=infra init \
     -backend-config="bucket=$(terraform -chdir=infra/bootstrap output -raw state_bucket)"
   terraform -chdir=infra plan -out=infra.tfplan
   terraform -chdir=infra apply infra.tfplan
   ```

3. **GitHub.** Create the environment `production` and limit its deployment branches to `main`. Then store
   the role as a secret in the environment and turn deploy on. The value goes through a pipe and is never
   shown:

   ```sh
   terraform -chdir=infra output -raw deploy_role_arn | gh secret set AWS_DEPLOY_ROLE_ARN --env production
   gh variable set DEPLOY_ENABLED --body true
   ```

4. **The first deploy.** The next run for a push to `main` creates the cluster and the service. A run that
   is started again reads the variable as it is then, so a run that was skipped can be started again
   instead of waiting for the next merge.

## Verifying a deploy

The last step of the deploy job asks `/healthz` over HTTPS until the answer has the commit of the run, and
fails the run otherwise. The deploy action itself does not fail when ECS rolls a deployment back, so this
step is what decides. To check by hand, compare the answer with the last commit on `main`:

```sh
curl https://co-e2cc7e9e91e045bdab77818c71861b63.ecs.eu-north-1.on.aws/healthz
git fetch origin
git rev-parse origin/main
```

The `production` environment on GitHub lists every deployment with its commit and a link to the service.

## Rolling back

Revert the commit through a pull request. The merge goes the same way as every other change: it is tested,
scanned and deployed, and the service then runs the reverted code. When this was written, on 2026-12-06, no
rollback had been needed. Three updates of the running service had gone the same way, each in about ten
minutes from the merge to a finished run.

The service is also set to go back by itself when a new version does not become healthy or the alarm
fires. The alarm counts 4xx responses as well as 5xx, and the service answers 404 on every path except
`/healthz`, so persistent requests to other paths during an update can make ECS roll it back. The run then
fails in the step that checks `/healthz`, and the old version keeps running. This had not happened when
this was written.

Starting the run of a merge again deploys its commit once more. An image tag in the ECR repository cannot
be overwritten, so a run that has already pushed its image skips the push and deploys the image that is
already there. ECS then makes a new deployment with the same image, which takes about as long as an update.
This was tried on 2026-12-06 with the run of the newest commit. Doing it with an older run, to go back to
its commit, is not tested.

## Turning deploy off, and tearing it down

Setting `DEPLOY_ENABLED` to anything but `true` skips the deploy job, so a merge does not build up a
deployment that has been torn down. This was tried on 2026-12-06: with the variable set to `false`, a run
that was started again passed its three other jobs and skipped the deploy job.

The teardown had not been run when this was written. The plan, in this order:

1. Turn deploy off: `gh variable set DEPLOY_ENABLED --body false`.
2. Delete the service with `aws ecs delete-express-gateway-service` and the ARN of the service. Terraform
   does not own the service, because the deploy job creates it. AWS writes that this also removes the
   cluster and the load balancer.
3. Check that the load balancer is gone with `aws elbv2 describe-load-balancers`, and the cluster with
   `aws ecs list-clusters`. The load balancer is what would keep costing money if it were left behind.
4. Run `terraform destroy` in `infra`. The ECR repository with its images and the log group with its logs
   go with it.
5. Empty the state bucket, with all versions of its objects, and run `terraform destroy` in
   `infra/bootstrap`.

## Not tested

When this was written, on 2026-12-06, the following had not been tested:

- Two deploys at the same time. The deploy job has a concurrency group of its own: one deploy runs, one
  waits, and a newer one replaces the one that waits.
- Rolling back by starting an older run again.
- A deployment that ECS rolls back.
- What `can_admins_bypass: true` on the `production` environment lets an administrator do.
- The teardown, and building everything up again from these steps.
