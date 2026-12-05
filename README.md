# Nimbus-Systems

[![CI](https://github.com/M1eken/Nimbus-Systems/actions/workflows/ci.yml/badge.svg)](https://github.com/M1eken/Nimbus-Systems/actions/workflows/ci.yml)
[![CodeQL](https://github.com/M1eken/Nimbus-Systems/actions/workflows/codeql.yml/badge.svg)](https://github.com/M1eken/Nimbus-Systems/actions/workflows/codeql.yml)
[![License: GPL v3](https://img.shields.io/badge/license-GPL--3.0--or--later-blue.svg)](LICENSE)

An open-source platform for running a fleet of Minecraft servers (Java and Bedrock)
on cheap, mismatched home hardware, managed from a web app, with no single point
of failure and security as the first design rule.

> **Status: Phase 0 (foundation).** Nothing here is usable yet. See the
> [roadmap](docs/roadmap.md) and the [Phase 0 guide](docs/phase-0-guide.md).

## Design in one paragraph
One Go binary, `nimbusctl`, implements five *roles*: **agent** (runs containers),
**control** (web UI, API, scheduler), **edge** (public ingress, wake-on-join),
**store** (encrypted backups) and **witness** (quorum vote). Any machine can take
any role, so the same code runs on one laptop or a multi-device cluster. Only the
edge is exposed to the internet; everything else talks over WireGuard + mTLS.

## Priorities
1. Security 2. Sturdiness 3. Features 4. Ease of use. When they conflict, the higher one wins and the decision is recorded in [docs/adr](docs/adr).

## Documentation
| Document | Purpose |
|---|---|
| [docs/phase-0-guide.md](docs/phase-0-guide.md) | Step-by-step setup, with the reasoning behind each step |
| [docs/threat-model.md](docs/threat-model.md) | Assets, actors, attack paths |
| [docs/adr/](docs/adr) | Architecture Decision Records |
| [docs/phase-0-exit-checklist.md](docs/phase-0-exit-checklist.md) | Gate for leaving Phase 0 |
| [spikes/](spikes) | Throwaway experiments retiring technical risk |
| [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | Project rules |

## Development
```bash
make help     # list targets
make check    # format, lint, test, vulnerability scan, build
```

## License
GPL-3.0-or-later. See [LICENSE](LICENSE) and [ADR-0002](docs/adr/0002-license.md).
Minecraft is a trademark of Mojang AB/Microsoft. This project is not affiliated with or endorsed by them.
Server jars are never bundled or redistributed; they are downloaded from official sources at runtime.
