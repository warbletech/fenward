# Contributing

Thanks for contributing to this Warble OSS component.

## Flock home

- Community site: https://warbleoss.org
- Umbrella repo: https://github.com/warbletech/warble-army
- Full guide: https://github.com/warbletech/warble-army/blob/main/docs/cncf/CONTRIBUTING.md

## Pull requests

1. Prefer small, focused PRs.
2. Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`).
3. By contributing, you agree your work is licensed under **Apache-2.0** (see LICENSE).

## Security

Report privately via [SECURITY.md](SECURITY.md).

## Good first issues

Issues labeled `good first issue` are small, self-contained tasks written for first-time
contributors. Filter this repository's issues by that label to find them. Issues also labeled
`help wanted` are ones where maintainers especially welcome outside help.

**Picking one up**

1. Comment on the issue to claim it. A maintainer will assign it to you. If there is no update in
   two weeks, we may offer it to someone else.
2. Fork the repository and create a focused branch from the default branch.
3. Make the change, and run the checks in the issue's "How to verify locally" section.
4. Open a pull request that links the issue (`Fixes #<number>`). Use a
   [Conventional Commits](https://www.conventionalcommits.org/) title (`docs:`, `fix:`, `feat:`).
5. Sign off every commit (`git commit -s`, see the DCO section below).

Stuck? Ask in the issue thread. Questions are welcome, and nobody will mind.

**Writing one (maintainers)**

A good first issue:

- takes a newcomer a few hours at most, and is a single, focused pull request;
- names the files to open first and, where possible, a similar change to copy from;
- says what "done" looks like as a checklist;
- gives the exact commands to verify the change locally;
- needs no private infrastructure, credentials or unresolved design decisions.

Use the **Good first issue** form (`.github/ISSUE_TEMPLATE/good_first_issue.yml`) so every
issue has the same shape. Remove the label if a task turns out to need more context than a
newcomer should have to find.

## Proposing an enhancement

Have an idea for a new capability or an improvement to an existing one?

1. Search existing issues first.
2. Open an issue with the **Enhancement** form. Start with the problem or use case, then the
   behavior you propose and the alternatives you considered.
3. Keep each issue to one capability. Large ideas are easier to land as a tracking issue plus
   small follow-up issues.
4. Wait for maintainer feedback on the design before writing a large pull request. Small
   changes can go straight to a pull request.

Maintainers triage enhancements against this repository's README and ROADMAP.md (where one
exists), and decide whether and when to accept them. Opening an issue does not guarantee it will
be accepted. Once the design is agreed, we may label it `help wanted`, or `good first issue` if it
is newcomer-sized.

Security problems are never filed as issues. Follow SECURITY.md to report them privately.

All contributions are licensed under Apache-2.0 (see LICENSE).

## Developer Certificate of Origin (DCO)

Contributions are accepted under the
[Developer Certificate of Origin 1.1](https://developercertificate.org/).
Sign off every commit to certify it:

```bash
git commit -s -m "docs: describe the change"
# adds: Signed-off-by: Your Name <you@example.com>
```

If you forgot, run `git commit --amend -s` (or `git rebase --signoff main`) and
force-push your branch. There is no CLA. Sign-off is separate from commit
*signing* (GPG/SSH). Automated sign-off checks may not be enabled in every
repository yet; maintainers will still ask for it in review.

## Governance

See [GOVERNANCE.md](GOVERNANCE.md), [MAINTAINERS.md](MAINTAINERS.md) and [ROADMAP.md](ROADMAP.md).
