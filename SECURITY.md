# Security Policy

Security is the project's first priority. Thank you for helping keep users safe.

## Reporting a vulnerability
**Do not open a public issue, discussion or pull request.**

Use GitHub **Private Vulnerability Reporting**:
<https://github.com/M1eken/Nimbus-Systems/security/advisories/new>

Please include: affected version/commit, which role (control, agent, edge, store, witness), steps to reproduce or a proof of concept, and the impact you expect. If you cannot use GitHub, open a public issue that says only "I need a private security contact" (no details) and a maintainer will arrange one.

## What to expect
| Step | Target |
|---|---|
| Acknowledgement | within 3 days |
| Initial assessment and severity (CVSS v3.1/v4.0) | within 7 days |
| Fix or mitigation, critical/high | within 30 days |
| Fix, medium/low | next scheduled release |
| Public disclosure | coordinated, by default **90 days** after the report or when a fix ships, whichever is first |

We will credit you in the advisory unless you prefer anonymity. This is a volunteer project: these are targets, not contractual guarantees.

## Supported versions
Until 1.0 only the latest `main` and the latest tagged release receive security fixes. After 1.0 this table will list supported minor versions.

| Version | Supported |
|---|---|
| `main` | yes |
| latest release | yes |
| older | no |

## Scope
In scope: all code in this repository, official blueprints, release artifacts, default configuration, and documentation that could lead to insecure setups.
Out of scope: vulnerabilities in Minecraft/Mojang software, itzg images, third-party mods and modpacks (report to their authors; we will help coordinate), denial of service by volumetric traffic (a documented non-goal), social engineering, and findings that need already-compromised admin access.

## Safe harbour
If you act in good faith, avoid privacy violations and service disruption, only test systems you own, and give us reasonable time to fix, we will not pursue legal action and will work with you.

## Our commitments
Private fixes, coordinated disclosure, advisories with CVE where appropriate, signed releases, SBOM, dependency and secret scanning in CI. See the [threat model](docs/threat-model.md).
