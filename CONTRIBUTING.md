# Contributing to Nimbus-Systems

Thank you for helping.

By participating you agree to the [Code of Conduct](CODE_OF_CONDUCT.md). **Security issues never go in public issues**: see [SECURITY.md](SECURITY.md).

## 1. Ways to contribute
Bug reports, documentation fixes, tests, blueprints (new games), translations, and code. Small, focused contributions are the easiest to review. For anything large, open a feature request first so we agree on the design before you invest time.

## 2. Development setup
Requirements: Go (version in `go.mod`), `make`, Podman or Docker, `golangci-lint`, `govulncheck`.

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

## 4. Commits
### Conventional Commits
Format: `type(scope): summary`, for example `feat(edge): add per-IP connection cap`.
Types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`, `ci`, `chore`, `security`. Breaking change: `feat!:` plus a `BREAKING CHANGE:` footer.

### Signed commits (cryptographic)
Every commit must be **signed** (GPG or SSH key). GitHub shows a "Verified" badge.

### Sign-off (legal): DCO
Every commit must also carry `Signed-off-by: Your Name <you@example.com>` (`git commit -s`).

## 5. Code standards
- Go: `gofmt`, `golangci-lint` clean (config in `.golangci.yml`), exported identifiers documented.
- **Tests are required** for new behaviour. Security-sensitive code (path handling, parsers, auth) needs table-driven tests including hostile inputs.
- Errors are wrapped with context (`fmt.Errorf("pull image: %w", err)`); never log secrets.
- Prefer the standard library. Every new dependency must be justified in the PR.
- No hardcoded configuration.

## 6. Security-sensitive areas
Changes under `internal/auth`, `internal/crypto`, `internal/edge`, `.github/`, or to the threat model need **two reviewers** (enforced via `CODEOWNERS` once a second maintainer exists) and a note under "Security impact" in the PR.

## 7. Documentation
A feature is not done until its documentation and, for anything that can alert, its runbook exist.

## 8. Reviews
Reviewers: be kind, be specific, explain *why*.
