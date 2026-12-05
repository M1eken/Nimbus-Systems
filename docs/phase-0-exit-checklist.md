# Phase 0 exit checklist

Gate rule (Part C): all exit criteria pass, docs written, CI green. Tick each box with a link to evidence.

## Exit: repo and CI live
- [ ] Repository public with README, LICENSE (GPLv3 text), CONTRIBUTING, SECURITY, CODE_OF_CONDUCT
- [ ] Repo layout matches sheet A12 (`/cmd /internal /blueprints /web /deploy /docs /tests`)
- [ ] CI green on `main`: build, vet, test (race), lint, govulncheck, gitleaks, CodeQL
- [ ] Dependency review runs on PRs; Dependabot enabled
- [ ] Branch ruleset on `main`: PR required, status checks required, **signed commits required**, no force-push, no deletion
- [ ] All commits on `main` show "Verified"
- [ ] Issue forms and PR template visible in GitHub UI
- [ ] Private vulnerability reporting, secret scanning and push protection enabled

## Exit: threat model reviewed
- [ ] Self-review after a one-week gap, changes committed
- [ ] External reader feedback recorded
- [ ] Every attack path has a mitigation reference or an accepted-risk note
- [ ] Enforcement contact in CODE_OF_CONDUCT set

## Exit: spikes proven or design adjusted
- [ ] Spike 01 findings table filled; container runs rootless on Podman; hardening question answered
- [ ] Spike 02 findings table filled; live manifest parsed; jar hash verified
- [ ] Spike 03 findings table filled; vanilla client sees sleeping MOTD, join wakes server, retry works
- [ ] Any broken assumption has an ADR and an update to the architecture

## Housekeeping
- [ ] Milestones `Phase 0` .. `Phase 9` created; Phase 1 issues drafted
- [ ] GitHub Actions pinned to commit SHAs (or tracked as an issue)
- [ ] Open decisions from sheet A14 confirmed (ADR-0002 license variant)
