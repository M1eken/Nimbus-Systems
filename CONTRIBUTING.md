# Contributing to Nimbus-Systems

Thank you for helping. This document explains *how* we work and *why*, so the rules feel logical rather than arbitrary.

By participating you agree to the [Code of Conduct](CODE_OF_CONDUCT.md). **Security issues never go in public issues**: see [SECURITY.md](SECURITY.md).

## 1. Ways to contribute
Bug reports, documentation fixes, tests, blueprints (new games), translations, and code. Small, focused contributions are the easiest to review. For anything large, open a feature request first so we agree on the design before you invest time.

## 2. Development setup
Requirements: Go (version in `go.mod`), `make`, Podman or Docker, `golangci-lint`, `govulncheck`. Step-by-step instructions for Fedora are in [docs/phase-0-guide.md](docs/phase-0-guide.md).

```bash
git clone git@github.com:<you>/Nimbus-Systems.git
cd Nimbus-Systems
make check
```
`make check` runs exactly what CI runs. If it is green locally, CI will be green.

## 3. Workflow (trunk-based development)
`main` is always releasable and protected: nobody pushes to it directly.
1. Fork (or branch, if you are a maintainer) from `main`. Use short-lived branches: `feat/wake-proxy`, `fix/path-jail`.
2. Make small commits. Keep a branch alive for days, not weeks: long-lived branches cause painful merges.
3. Open a Pull Request. Fill in the template. CI must pass.
4. Address review comments by pushing new commits.
5. A maintainer squash-merges. The squash title becomes the changelog entry, so make it a good Conventional Commit.

*Why trunk-based?* It is the practice associated with high-performing teams in the DORA research: frequent small merges beat big-bang integrations.

## 4. Commits
### Conventional Commits
Format: `type(scope): summary`, for example `feat(edge): add per-IP connection cap`.
Types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`, `ci`, `chore`, `security`. Breaking change: `feat!:` plus a `BREAKING CHANGE:` footer.
*Why:* tools can generate the changelog and compute the next semantic version automatically.

### Signed commits (cryptographic)
Every commit must be **signed** (GPG or SSH key). GitHub shows a "Verified" badge. *Why:* without it, anyone can claim to be you with `git config user.name`. Signing is a supply-chain control (requirement N-07).

### Sign-off (legal): DCO
Every commit must also carry `Signed-off-by: Your Name <you@example.com>` (`git commit -s`). This certifies the [Developer Certificate of Origin](https://developercertificate.org/): you wrote the code or have the right to submit it under the project license. These are two different things: *signature* proves **who**, *sign-off* certifies **rights**. The Linux kernel uses the same model.

## 5. Code standards
- Go: `gofmt`, `golangci-lint` clean (config in `.golangci.yml`), exported identifiers documented.
- **Tests are required** for new behaviour. Security-sensitive code (path handling, parsers, auth) needs table-driven tests including hostile inputs.
- Errors are wrapped with context (`fmt.Errorf("pull image: %w", err)`); never log secrets.
- Prefer the standard library. Every new dependency must be justified in the PR: it is attack surface (see threat model, AP-12).
- No hardcoded configuration (N-06). All user-facing strings go through i18n (N-10).

## 6. Security-sensitive areas
Changes under `internal/auth`, `internal/crypto`, `internal/edge`, `.github/`, or to the threat model need **two reviewers** (enforced via `CODEOWNERS` once a second maintainer exists) and a note under "Security impact" in the PR.

## 7. Documentation
A feature is not done until its documentation and, for anything that can alert, its runbook exist.

## 8. Reviews
Reviewers: be kind, be specific, explain *why*. Authors: review comments are about the code, not you. Prefer "what if X happens?" over "this is wrong".

## 9. Releases
Maintainers follow the release process in the project sheet: semantic versioning, reproducible builds, signed artifacts, SBOM.
