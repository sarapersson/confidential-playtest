# Evidence for issue #5: the pipeline that tests and scans every change

Collected on 2026-12-06 (CET) from `main` at commit `6a14ec3`. The workflow was merged on 2026-12-01 with
pull request #13, as commit `9969e5d`, and the two runs that the evidence rests on are from that day: run
46700420158, for the push to `main` when the pull request was merged, and run 46705080780, on the test pull
request #14. GitHub deletes runs and their logs after 90 days, so what is needed from them is saved here as
text.

The files hold the output of read-only commands against the GitHub API and this repository, and excerpts
from the public logs of the two runs. Lines starting with `#` are added afterwards: the command or a
heading. Two files differ. In [workflow.txt](workflow.txt) the comments of the workflow file also start with
`#`, and the added lines there start with `# git show` or `# the same file`.
[local-failure-cases.txt](local-failure-cases.txt) says at its top which of its lines are added. In the log
excerpts the job column, the color codes and the byte order marks are removed, each line starts with the
name of its step, the progress bar of one download is shortened, and `***` is GitHub's own masking. The
output from the API holds selected fields. GitHub's times are in UTC, except in
[ruleset.txt](ruleset.txt), where they have the offset `+01:00`. Two files are not from GitHub:
[merge-rejected.txt](merge-rejected.txt) is copied from the terminal on 2026-12-01, and
[local-failure-cases.txt](local-failure-cases.txt) is from a local run on 2026-12-06.

## Acceptance criteria

The rows follow the order of the criteria in
[issue #5](https://github.com/sarapersson/confidential-playtest/issues/5), followed by the line under Done.
Links to code go to a commit: `9969e5d` for the workflow as it was merged, and `6a14ec3` for the repository
as it is today. What has not been tested is listed at the end.

| Criterion | Result | Files |
| --- | --- | --- |
| The triggers, no path filters, and `contents: read` as the only permission | [The triggers](https://github.com/sarapersson/confidential-playtest/blob/9969e5dca1e5900181f580a7c5383fee03a78e87/.github/workflows/ci.yml#L5-L16) are `pull_request`, `push` to `main` and `schedule`, and the file has no `paths` filter. The list of runs has a run for each of the pull requests #13 to #16, for each of the three merges to `main`, and three scheduled runs. Pull request #16 changed only files under `docs/`. `contents: read` was the only permission when the workflow was merged. What has changed since is in "The permissions today" below, and the scheduled runs are in "The daily run" | [workflow.txt](workflow.txt), [runs.txt](runs.txt) |
| The five checks on the code, and a problem from any of them fails the run | `gofmt`, `go vet`, `go fix -diff`, `golangci-lint` and `go test -race ./...` [ran](https://github.com/sarapersson/confidential-playtest/blob/9969e5dca1e5900181f580a7c5383fee03a78e87/.github/workflows/ci.yml#L45-L73) and passed in the run on `main`. No run on GitHub shows one of them failing. Run locally, each command exits with 0 on the code on `main` and with 1 when a file with a fault of its kind is added. The failed run shows what a step with a command that exits with another code than 0 does: its job fails, and the steps `Lint` and `Test` after it are skipped. `Lint` runs the linter through an action, and [the action](https://github.com/golangci/golangci-lint-action/blob/ba0d7d2ec06a0ea1cb5fa41b2e4a3ab91d21278a/src/run.ts#L103-L115) marks the step as failed when the linter exits with another code than 0 | [passing-run-log.txt](passing-run-log.txt), [local-failure-cases.txt](local-failure-cases.txt), [failed-run.txt](failed-run.txt) |
| govulncheck, and a vulnerability in code that is called fails the run | On `main` it scanned the module and the go1.27.4 standard library and found nothing. In the failed run it also scanned `golang.org/x/text` v0.3.7 and found GO-2022-1059 in a function that the code calls, and the step failed. It listed two more vulnerabilities in that module, in code that is not called | [passing-run-log.txt](passing-run-log.txt), [failed-run.txt](failed-run.txt) |
| A separate job builds the image, starts it and checks `/healthz` | The job `Build and scan the image` built the image and started it, and `/healthz` answered `{"status":"ok","version":"9969e5dca1e5900181f580a7c5383fee03a78e87"}`, the commit of the run. [The step](https://github.com/sarapersson/confidential-playtest/blob/9969e5dca1e5900181f580a7c5383fee03a78e87/.github/workflows/ci.yml#L96-L111) compares the two and printed `true` | [runs.txt](runs.txt), [passing-run-log.txt](passing-run-log.txt) |
| Trivy on the image, the gate, and exceptions in `.trivyignore` | In the same job, [one step](https://github.com/sarapersson/confidential-playtest/blob/9969e5dca1e5900181f580a7c5383fee03a78e87/.github/workflows/ci.yml#L113-L132) lists the findings at every level, and a second is the gate, with `severity: HIGH,CRITICAL`, `ignore-unfixed: true` and `exit-code: 1`. On `main` both found nothing in the operating system packages or in the Go binary. In the failed run the gate found three HIGH vulnerabilities with a fix in `golang.org/x/text` and exited with 1, and the job failed. There was no `.trivyignore` when the workflow was merged, so nothing was excepted in the two runs. [The file](https://github.com/sarapersson/confidential-playtest/blob/6a14ec3aac1ea9f791bfd545da9cc9c13101675e/.trivyignore) came with issue #6 and has one exception with its reason, for a finding in the Terraform code | [passing-run-log.txt](passing-run-log.txt), [failed-run.txt](failed-run.txt) |
| The README on findings and exceptions | The section "Pipeline" of the README, [as it was merged](https://github.com/sarapersson/confidential-playtest/blob/9969e5dca1e5900181f580a7c5383fee03a78e87/README.md#L53-L89) and [as it is today](https://github.com/sarapersson/confidential-playtest/blob/6a14ec3aac1ea9f791bfd545da9cc9c13101675e/README.md#L54-L101), with the Terraform checks and the deploy job from issue #6 added | |
| The workflow has passed once, and the ruleset then requires its checks | The workflow passed twice on pull request #13, first in run 46692750731, which started at 16:34 UTC on 2026-12-01. At 17:09 the ruleset `protect-main` got the rule `required_status_checks` with the two jobs, and at 17:12 the pull request was merged. The version of the ruleset before that has no such rule. Both checks must come from the app GitHub Actions. Since 2026-12-02 the ruleset requires a third check, the Terraform job from issue #6 | [runs.txt](runs.txt), [ruleset.txt](ruleset.txt) |
| The test pull request: both scans fail, it cannot be merged, and it is closed without merging | Pull request #14 added `golang.org/x/text` v0.3.7 and a call to `language.ParseAcceptLanguage`. The vulnerability is GO-2022-1059, which Trivy lists as CVE-2022-32149: HIGH, fixed in v0.3.8. Both jobs failed in run 46705080780, the first in the govulncheck step and the second in the Trivy gate. `gh pr merge` answered that "the base branch policy prohibits the merge". The pull request is closed and not merged, and `main` is the only branch | [test-pull-request.txt](test-pull-request.txt), [failed-run.txt](failed-run.txt), [merge-rejected.txt](merge-rejected.txt) |
| Done: merged through a pull request, with the two runs and the ruleset in `docs/evidence/` and linked in a comment in the issue | Pull request #13 was merged as `9969e5d`. The passing run is [46700420158](https://github.com/sarapersson/confidential-playtest/actions/runs/46700420158) and the failed run is [46705080780](https://github.com/sarapersson/confidential-playtest/actions/runs/46705080780). The comment in the issue is written when this folder is on `main` | [runs.txt](runs.txt), [failed-run.txt](failed-run.txt), [ruleset.txt](ruleset.txt) |

## Reading the logs

- A run on a pull request does not test the last commit of the branch. GitHub merges the branch with `main`
  in a commit of its own and runs the workflow on that one: `GITHUB_SHA` is the "Last merge commit on the
  `GITHUB_REF` branch"
  ([GitHub Docs](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#pull_request),
  read on 2026-12-06). That is why `/healthz` answers `ceb9b0b…` in the failed run, while the API gives
  `413e9e2…`, the last commit of the branch, as the head of the run.
- govulncheck ends with `exit status 3`, and GitHub reports exit code 1. The step starts govulncheck with
  `go run`, and `go help run` says: "The exit status of Run is not the exit status of the compiled binary."
- In the Trivy tables the column Secrets shows `-`, "Not scanned", on both rows, although the log says
  `Secret scanning is enabled`. The two rows are the operating system packages and the Go binary. The two
  runs do not show what a secret in the image looks like.
- The gate step lists `version: v0.70.0` among its inputs. That is the default of the action and is not
  used: the step has `skip-setup-trivy: true` and runs the Trivy that the step before it installed, v0.76.2.
  In the failed run the gate step itself prints `current version is 0.76.2`.
- In the passing run, one of the two Trivy steps prints `Failed to save: Unable to reserve cache` when the
  job is cleaned up. Both steps save the cache of Trivy under the same key, and the other one had just saved
  it.
- The ruleset does not require a branch to be up to date with `main` before it is merged
  (`strict_required_status_checks_policy` is `false`). That is a choice. A pull request is tested as merged
  with `main` as it was when the run started. If `main` has moved since then, the merged result is tested by
  the run for the push to `main`, and
  [the deploy job waits for that](https://github.com/sarapersson/confidential-playtest/blob/6a14ec3aac1ea9f791bfd545da9cc9c13101675e/.github/workflows/ci.yml#L212).
- The answer in [merge-rejected.txt](merge-rejected.txt) is written by `gh`, not by GitHub. `gh` asks GitHub
  for the state of the pull request and stops when it is blocked, without sending the merge
  ([the source of gh v2.106.0](https://github.com/cli/cli/blob/529111a21612ff1e29dc45e567a157df24e0e243/pkg/cmd/pr/merge/merge.go#L242-L279);
  which version ran on 2026-12-01 is not recorded). What GitHub itself says is `"mergeable_state": "blocked"`
  in [test-pull-request.txt](test-pull-request.txt).
- The message from `gh pr merge` mentions the flag `--admin`. It was not tried. The ruleset has an empty
  bypass list, and the API answers `current_user_can_bypass: never` for the owner of the repository.

## The permissions today

When the workflow was merged, `contents: read` at the top of the file was its only permission. Pull request
#15, for issue #6, added a deploy job with a permission of its own,
[`id-token: write`](https://github.com/sarapersson/confidential-playtest/blob/6a14ec3aac1ea9f791bfd545da9cc9c13101675e/.github/workflows/ci.yml#L224-L225),
which the job uses to log in to AWS. The words "its only permission" in the first criterion were true for
the file as it was merged. Today they are true for the three jobs that test and scan, and not for the file
as a whole. The three scheduled runs used the file with the deploy job in it, and the job was skipped in
each of them.

## The daily run

The schedule is `23 5 * * *`, 05:23 UTC, and has not changed since the workflow was merged. No scheduled run
started on 2 December, the first morning after the merge. The runs on 3, 4 and 5 December started at 05:16,
06:05 and 14:29 UTC. Each ran the three jobs that test and scan on `main`, and all passed. On 6 December no
scheduled run had started at 11:38 UTC, when the list of runs was read. GitHub writes
that the schedule event "can be delayed during periods of high loads of GitHub Actions workflow runs" and
that "some queued jobs may be dropped"
([GitHub Docs](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule),
read on 2026-12-06). Why no run started on 2 December, and why one started before its time, is not known.
Since pull request #15 the workflow can also be started by hand.

## Not covered here

- A run on GitHub where the formatting, `go vet`, `go fix -diff`, the linter or a test fails. Those five are
  tried locally only.
- A vulnerability in the Go standard library, and a vulnerable module whose vulnerable function is not
  called.
- An image that does not start, or that reports another commit than the one it is built from.
- A secret in the image, a finding below HIGH and a vulnerability without a fix. The README says that the
  gate stops the first and that the listing step shows the other two.
- An exception in `.trivyignore` for a finding in the image.
- A scheduled run that fails, and who is told about it.
- A pull request whose branch is behind `main` when it is merged.
