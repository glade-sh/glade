# Governance

Glade is a maintainer-led open source project. This page says who makes
decisions, how they are made, and what each role does.

## Roles

| Role | Who | Responsibilities |
|---|---|---|
| Maintainer | Matt Simonis ([@mattsimonis](https://github.com/mattsimonis)) | Sets direction and the [roadmap](ROADMAP.md). Reviews and merges pull requests. Triages issues. Cuts and signs releases. Handles security reports. Enforces the [code of conduct](CODE_OF_CONDUCT.md). Administers the GitHub organization, release workflow, and the glade.sh domains. |
| Security contact | The maintainer, through [private reporting](https://github.com/glade-sh/glade/security/advisories/new) or [security@glade.sh](mailto:security@glade.sh) | Acknowledges, assesses, and fixes vulnerability reports under the [response process](SECURITY.md#response-process). |
| Conduct contact | The maintainer, through [conduct@glade.sh](mailto:conduct@glade.sh) | Receives and resolves code of conduct reports. |
| Contributor | Anyone who opens an issue or pull request | Follows [CONTRIBUTING.md](CONTRIBUTING.md), including tests, coding standards, and the DCO sign-off. |

The maintainer list lives in this file. A change to it is a pull request.

## How decisions are made

- **Day-to-day changes.** The maintainer decides in the pull request or issue.
  A pull request merges when required CI passes and the maintainer approves.
- **Salesforce behavior.** Native Salesforce behavior decides what is correct.
  A change that disagrees with captured native evidence does not merge, even
  if it is faster or simpler. See [COMPATIBILITY.md](docs/COMPATIBILITY.md).
- **Larger changes.** New commands, storage format changes, plugin protocol
  changes, and anything that breaks the [CLI output contract](docs/CLI_OUTPUT_CONTRACT.md)
  start as an issue so users can comment before work begins.
- **Releases.** The maintainer cuts releases under the [release policy](docs/RELEASE_POLICY.md).
  A tag publishes only after the exact-SHA required CI and Salesforce
  correctness checks pass.
- **Disagreements.** Raise them in the issue or pull request. The maintainer
  makes the final call and records the reason there.

## Becoming a maintainer

A contributor with a record of sustained, high-quality contributions and
reviews can be invited by the maintainer. The invitation and acceptance are
recorded by a pull request to this file.

## Changing this document

Changes to governance are pull requests to this file, open for comment for at
least seven days before they merge.
