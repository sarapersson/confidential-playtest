# Evidence for issue #6: deploy to AWS from the pipeline

Collected on 2026-12-02 (CET) from `main` at commit `e1752d8`, after pull request #15 was merged and the
service had been deployed once; [ecr-scan.txt](ecr-scan.txt) was read on 2026-12-05. The files hold the
output of read-only commands against GitHub, AWS, the deployed service and this repository, and excerpts from
the public log of run 46856009361. Lines starting with `#` are added afterwards: the command, its exit code
or a heading. Three values are replaced everywhere: the AWS account ID (`XXXXXXXXXXXX`), the name of the
state bucket (`<state-bucket>`) and the unique ID of the deploy role (`<role-id>`). In the log excerpts the
color codes and the byte order marks are removed, and `***` is GitHub's own masking. The output from the
GitHub API holds selected fields, except in [environment.txt](environment.txt), where the lists of secrets
and variables are complete. The description of the service in [service.txt](service.txt) holds selected
fields, without the network IDs.

Run 46856009361 is the run for the push to `main` when the pull request was merged. Its first attempt ran
before the variable `DEPLOY_ENABLED` existed and skipped the deploy job. The secret and the variable were then
added and the run was started again. The second attempt ran all four jobs and deployed the service.

## Acceptance criteria

The rows follow the order of the criteria in
[issue #6](https://github.com/sarapersson/confidential-playtest/issues/6) and cover the first eleven,
followed by the line under Done. The last three criteria are about the documentation, which is in
[`docs/deployment.md`](../../deployment.md). What these files do not cover is listed at the end.

| Criterion | Result | Files |
| --- | --- | --- |
| An EU region with ECS Express Mode | The service runs in `eu-north-1` and is `ACTIVE` | [service.txt](service.txt) |
| The state bucket and the lock | The bucket is in the state of the bootstrap configuration. Versioning, encryption and the block on public access are on. The version history of the bucket has six lock files from `use_lockfile`, each removed again | [aws-resources.txt](aws-resources.txt), [terraform-state.txt](terraform-state.txt) |
| Terraform is applied locally and creates the resources | The repository with immutable tags, the three roles, the service-linked role for ECS, the log group with 30 days of retention and the OIDC provider are in AWS and in the Terraform state, and `terraform plan` reports no changes. [The Terraform job](https://github.com/sarapersson/confidential-playtest/blob/e1752d8b9446690ad102885b7c7dea9790946e82/.github/workflows/ci.yml#L157-L203) only checks the code, and the AWS policy simulator denies the deploy role reading and writing the state | [aws-resources.txt](aws-resources.txt), [terraform-state.txt](terraform-state.txt), [deploy-role-simulation.txt](deploy-role-simulation.txt) |
| What the deploy role trusts and may do | The trust policy requires a job in the `production` environment of this repository. The policy simulator gives the expected answer in all 25 cases: eleven that the policy is meant to allow are allowed, and fourteen that it is meant to deny are denied. Three statements are not limited to one named resource: the login to ECR, which AWS issues for the whole registry, and task definitions and gateways, whose names ECS chooses | [aws-resources.txt](aws-resources.txt), [deploy-role-simulation.txt](deploy-role-simulation.txt) |
| The `production` environment accepts only `main` | The only branch policy of the environment is `main` | [environment.txt](environment.txt) |
| The Terraform checks, required by the ruleset | `terraform fmt -check`, `terraform validate` and the Trivy gate passed in the run. The listing step shows three LOW findings, below the gate. The ruleset requires the job `Check the Terraform code` | [terraform-job-log.txt](terraform-job-log.txt), [ruleset.txt](ruleset.txt) |
| The scanned image is the one that is pushed, by the only job with `id-token: write` | The deploy job downloaded the artifact that the image job uploaded after the scan, with the same ID and SHA-256, and pushed the image in it with the commit as the tag. `id-token: write` occurs once in the workflow, [on the deploy job](https://github.com/sarapersson/confidential-playtest/blob/e1752d8b9446690ad102885b7c7dea9790946e82/.github/workflows/ci.yml#L224-L225) | [run.txt](run.txt), [image-job-log.txt](image-job-log.txt), [deploy-job-log.txt](deploy-job-log.txt) |
| The service and its settings | The action created the service. Read from AWS: port 8080, `/healthz`, the log group, 256 CPU units (0.25 vCPU), 512 MiB, and scaling from 1 to 1 task | [deploy-job-log.txt](deploy-job-log.txt), [service.txt](service.txt) |
| One deploy at a time, and `/healthz` decides | In the run, the check got the version of the commit over HTTPS on the first attempt. Run by hand, the script of the step exits with 1 for another commit, for a missing address and when nothing answers. The deploy job has [a concurrency group of its own](https://github.com/sarapersson/confidential-playtest/blob/e1752d8b9446690ad102885b7c7dea9790946e82/.github/workflows/ci.yml#L219-L223) | [deploy-job-log.txt](deploy-job-log.txt), [healthz-check-step.txt](healthz-check-step.txt), [service.txt](service.txt) |
| Deploy can be turned off | Before the variable existed, the deploy job was skipped. With `DEPLOY_ENABLED` set to `true`, it ran | [run.txt](run.txt), [environment.txt](environment.txt) |
| No long-lived keys and no private details | The only secret is `AWS_DEPLOY_ROLE_ARN`, which names a role and is not a key. The account ID, the name of the bucket and AWS access key IDs are not in the commit or in the four logs that were searched, and the only email addresses are the owner's noreply address at GitHub and GitHub's own `noreply@github.com`, the committer of the five merged pull requests. One exception is described below | [environment.txt](environment.txt), [private-details-search.txt](private-details-search.txt) |
| Done: a run that deploys, and the `/healthz` response | Run [46856009361](https://github.com/sarapersson/confidential-playtest/actions/runs/46856009361), second attempt. `/healthz` answered 200 with `{"status":"ok","version":"e1752d8b9446690ad102885b7c7dea9790946e82"}` | [run.txt](run.txt), [deploy-job-log.txt](deploy-job-log.txt), [service.txt](service.txt) |

The address answers only while the service is deployed. In the summary of the run, the link after `Service:`
goes to the root of the service, which answers 404 like every path except `/healthz`.

ECR scanned the pushed image when it was pushed: the basic scan, which looks for operating system
vulnerabilities only, was complete within ten seconds, with no findings ([ecr-scan.txt](ecr-scan.txt)). The
new version of basic scanning does not return its result through `describe-images`, which is why that field
is `null` in [aws-resources.txt](aws-resources.txt).

## The role ID in the log

The login step prints one line with the unique ID of the role that the job assumed. The number of the account
is not in the log, but it can be worked out from that ID, so the log does not keep the account ID private.
AWS writes that account IDs "are not considered secret, sensitive, or confidential information" and "should be
used and shared carefully"
([AWS Account Management](https://docs.aws.amazon.com/accounts/latest/reference/manage-acct-identifiers.html),
read on 2026-12-02). The line is left in the log, and every deploy prints it again: the login action has no
setting for it in the releases that were checked, v6.3.0 to v6.3.2. In the files here the ID is replaced.

## Not covered here

- The last three criteria, about the documentation.
- An update of the service, a run that is started again after a successful deploy, and a rollback.
- Tearing the deployment down and building it up again.
- A job on another branch that tries to use the `production` environment. The environment has
  `can_admins_bypass: true`, which GitHub set when the environment was created, and what that allows has not
  been tested.
- Two deploys at the same time, and `DEPLOY_ENABLED` set to `false`.
- A run where a failing check stops the deploy job. The job
  [needs the three others](https://github.com/sarapersson/confidential-playtest/blob/e1752d8b9446690ad102885b7c7dea9790946e82/.github/workflows/ci.yml#L212).
