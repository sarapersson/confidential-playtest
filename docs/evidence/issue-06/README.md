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

Seven files were added on 2026-12-06, after pull request #20 was merged and `main` was at `9544758`. They hold
what was read from GitHub and AWS that day: [updates.txt](updates.txt), [deploy-disabled.txt](deploy-disabled.txt),
[environment-branch-test.txt](environment-branch-test.txt), [rerun-after-deploy.txt](rerun-after-deploy.txt),
[account-readings.txt](account-readings.txt), [region-restriction.txt](region-restriction.txt) and
[image-digests.txt](image-digests.txt). In [account-readings.txt](account-readings.txt), the IDs of network
resources are replaced by names in angle brackets.

Run 46856009361 is the run for the push to `main` when pull request #15 was merged. Its first attempt ran
before the variable `DEPLOY_ENABLED` existed and skipped the deploy job. The secret and the variable were then
added and the run was started again. The second attempt ran all four jobs and deployed the service.

## Acceptance criteria

The rows follow the order of the criteria in
[issue #6](https://github.com/sarapersson/confidential-playtest/issues/6) and cover the first eleven,
followed by the line under Done. The last three criteria are about the documentation, which is in
[`docs/deployment.md`](../../deployment.md); [account-readings.txt](account-readings.txt) holds the settings in the
account that it describes. What these files do not cover is listed at the end.

| Criterion | Result | Files |
| --- | --- | --- |
| An EU region with ECS Express Mode | The service runs in `eu-north-1` and is `ACTIVE`. On 2026-12-06, ECS answered in `eu-north-1` and was denied by a service control policy in the sixteen other regions that are enabled for the account | [service.txt](service.txt), [region-restriction.txt](region-restriction.txt) |
| The state bucket and the lock | The bucket is in the state of the bootstrap configuration. Versioning, encryption and the block on public access are on. The version history of the bucket has six lock files from `use_lockfile`, each removed again | [aws-resources.txt](aws-resources.txt), [terraform-state.txt](terraform-state.txt) |
| Terraform is applied locally and creates the resources | The repository with immutable tags, the three roles, the service-linked role for ECS, the log group with 30 days of retention and the OIDC provider are in AWS and in the Terraform state, and `terraform plan` reports no changes. [The Terraform job](https://github.com/sarapersson/confidential-playtest/blob/e1752d8b9446690ad102885b7c7dea9790946e82/.github/workflows/ci.yml#L157-L203) only checks the code, and the AWS policy simulator denies the deploy role reading and writing the state | [aws-resources.txt](aws-resources.txt), [terraform-state.txt](terraform-state.txt), [deploy-role-simulation.txt](deploy-role-simulation.txt) |
| What the deploy role trusts and may do | The trust policy requires a job in the `production` environment of this repository. The policy simulator gives the expected answer in all 25 cases: eleven that the policy is meant to allow are allowed, and fourteen that it is meant to deny are denied. Three statements are not limited to one named resource: the login to ECR, which AWS issues for the whole registry, and task definitions and gateways, whose names ECS chooses | [aws-resources.txt](aws-resources.txt), [deploy-role-simulation.txt](deploy-role-simulation.txt) |
| The `production` environment accepts only `main` | The only branch policy of the environment is `main`. On 2026-12-06 a job in pull request #18 asked for the environment, and GitHub refused it before any step ran | [environment.txt](environment.txt), [environment-branch-test.txt](environment-branch-test.txt) |
| The Terraform checks, required by the ruleset | `terraform fmt -check`, `terraform validate` and the Trivy gate passed in the run. The listing step shows three LOW findings, below the gate. The ruleset requires the job `Check the Terraform code` | [terraform-job-log.txt](terraform-job-log.txt), [ruleset.txt](ruleset.txt) |
| The scanned image is the one that is pushed, by the only job with `id-token: write` | The deploy job downloaded the artifact that the image job uploaded after the scan, with the same ID and SHA-256, and pushed the image in it with the commit as the tag. `id-token: write` occurs once in the workflow, [on the deploy job](https://github.com/sarapersson/confidential-playtest/blob/e1752d8b9446690ad102885b7c7dea9790946e82/.github/workflows/ci.yml#L224-L225). The two logs show different sha256 values for the same image: the image job shows the ID of the image, and the deploy job the digest of its manifest in ECR, which points to that ID (read from ECR on 2026-12-06) | [run.txt](run.txt), [image-job-log.txt](image-job-log.txt), [deploy-job-log.txt](deploy-job-log.txt), [image-digests.txt](image-digests.txt) |
| The service and its settings | The action created the service. Read from AWS: port 8080, `/healthz`, the log group, 256 CPU units (0.25 vCPU), 512 MiB, and scaling from 1 to 1 task. Four merges have updated it since, each in a run that ended with the new commit in the answer from `/healthz` | [deploy-job-log.txt](deploy-job-log.txt), [service.txt](service.txt), [updates.txt](updates.txt) |
| One deploy at a time, and `/healthz` decides | In the run, the check got the version of the commit over HTTPS on the first attempt. Run by hand, the script of the step exits with 1 for another commit, for a missing address and when nothing answers. The deploy job has [a concurrency group of its own](https://github.com/sarapersson/confidential-playtest/blob/e1752d8b9446690ad102885b7c7dea9790946e82/.github/workflows/ci.yml#L219-L223) | [deploy-job-log.txt](deploy-job-log.txt), [healthz-check-step.txt](healthz-check-step.txt), [service.txt](service.txt) |
| Deploy can be turned off | Before the variable existed, the deploy job was skipped. With `DEPLOY_ENABLED` set to `true`, it ran. On 2026-12-06, with the variable set to `false`, a run that was started again skipped it. GitHub does not keep the earlier value of a variable, so the file shows the skipped job and when the variable was last changed | [run.txt](run.txt), [environment.txt](environment.txt), [deploy-disabled.txt](deploy-disabled.txt) |
| No long-lived keys and no private details | The only secret is `AWS_DEPLOY_ROLE_ARN`, which names a role and is not a key. The account ID, the name of the bucket and AWS access key IDs are not in the commit or in the four logs that were searched, and the only email addresses are the owner's noreply address at GitHub and GitHub's own `noreply@github.com`, the committer of the five merged pull requests. One exception is described below | [environment.txt](environment.txt), [private-details-search.txt](private-details-search.txt) |
| Done: a run that deploys, and the `/healthz` response | Run [46856009361](https://github.com/sarapersson/confidential-playtest/actions/runs/46856009361), second attempt. `/healthz` answered 200 with `{"status":"ok","version":"e1752d8b9446690ad102885b7c7dea9790946e82"}` | [run.txt](run.txt), [deploy-job-log.txt](deploy-job-log.txt), [service.txt](service.txt) |

The address answers only while the service is deployed. In the summary of the run, the link after `Service:`
goes to the root of the service, which answers 404 like every path except `/healthz`.

ECR scanned the pushed image when it was pushed: the basic scan, which looks for operating system
vulnerabilities only, was complete within ten seconds, with no findings ([ecr-scan.txt](ecr-scan.txt)). The
new version of basic scanning does not return its result through `describe-images`, which is why that field
is `null` in [aws-resources.txt](aws-resources.txt).

## A run started again after a deploy

Until pull request #19, a run that was started again after it had deployed failed in the step that pushes the
image: the check for an existing tag needed a permission that the deploy role does not have, so the step pushed
and ECR refused to overwrite the tag. [rerun-after-deploy.txt](rerun-after-deploy.txt) shows two such runs, and
the run after the fix: its first attempt pushes the image, and its second finds the tag and skips the push. Both
attempts deploy. The file also lists the calls that the deploy role made to ECR, from CloudTrail.

## The role ID in the log

The login step prints one line with the unique ID of the role that the job assumed. The number of the account
is not in the log, but it can be worked out from that ID, so the log does not keep the account ID private.
AWS writes that account IDs "are not considered secret, sensitive, or confidential information" and "should be
used and shared carefully"
([AWS Account Management](https://docs.aws.amazon.com/accounts/latest/reference/manage-acct-identifiers.html),
read on 2026-12-02). The line is left in the log, and every deploy prints it again: the login action has no
setting for it in the releases that were checked, v6.3.0 to v6.3.2. In the files here the ID is replaced.

## Not covered here

- A rollback: a revert through a pull request, a deployment that ECS rolls back, and an older run started again.
- Tearing the deployment down and building it up again.
- Two deploys at the same time.
- What `can_admins_bypass: true` on the `production` environment allows. GitHub set it when the environment was
  created.
- A failing case for the Terraform checks. The files show that the checks passed, not that they stop a change;
  the failing cases were only tried locally.
- A run where a failing check stops the deploy job. The job
  [needs the three others](https://github.com/sarapersson/confidential-playtest/blob/e1752d8b9446690ad102885b7c7dea9790946e82/.github/workflows/ci.yml#L212).
