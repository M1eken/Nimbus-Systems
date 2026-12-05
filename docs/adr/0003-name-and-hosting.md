# ADR-0003: Project name, repository host, module path

- Status: Accepted
- Date: 2026-12-04

## Decision
- Name: **Nimbus-Systems** (working title MCCluster retired).
- Host: GitHub, `github.com/M1eken/Nimbus-Systems`.
- Go module path: `github.com/m1eken/nimbus-systems` (lowercase).
- Binary: `nimbusctl` (replaces `mcctl` from the sheet).

## Rationale
GitHub provides CI (Actions), code scanning, Dependabot, private vulnerability reporting and signed-commit enforcement for free on public repositories. Go module paths are case-sensitive and uppercase letters are awkward in the module proxy; lowercase is the community convention. GitHub URLs are case-insensitive, so both spellings reach the repo.

## Consequences
Hosting on a user account (not an organization) means one owner and no teams: acceptable for now. Moving to a GitHub organization later is easy (GitHub redirects), but the module path would change, so decide before the first tagged release.
