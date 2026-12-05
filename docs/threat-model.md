# Threat Model

| | |
|---|---|
| Status | Draft v0.1 (Phase 0). Must be reviewed before leaving Phase 0 |
| Method | Asset-centric analysis with **STRIDE** per trust boundary, attack paths scored by likelihood x impact |
| Scope | The architecture in project sheet Part B, standard and HA profiles |
| Owner | @M1eken |
| Review | On every change to a trust boundary, new role, new input type, and at each phase gate |

> **What is a threat model, and why now?** A threat model is a structured answer to four questions
> (Shostack): *What are we building? What can go wrong? What are we going to do about it? Did we do a good job?*
> Doing it **before** writing code is the cheapest moment to find design-level flaws: a flaw found in a
> document costs minutes; found after release it costs a CVE. Industry references: OWASP Threat Modeling
> Cookbook, Microsoft STRIDE, Shostack's *Threat Modeling: Designing for Security*.

## 1. System overview and trust boundaries

```mermaid
flowchart LR
  subgraph Internet["Zone 0: Internet (untrusted)"]
    P[Players]
    A[Admins / users]
    X[Attackers]
  end
  subgraph DMZ["Zone 1: Edge (exposed)"]
    E[edge]
  end
  subgraph Mesh["Zone 2: WireGuard mesh + mTLS (trusted-but-verified)"]
    C[control + DB]
    AG[agent + containers]
    S[store]
    W[witness]
  end
  subgraph Sandbox["Zone 3: Untrusted workloads"]
    MC[Minecraft containers, mods, modpacks]
  end
  subgraph Ext["Zone 4: Third-party services"]
    MJ[Mojang / CurseForge / Modrinth / FTB]
  end
  P -->|game ports| E
  A -->|HTTPS| E
  X -.-> E
  E --> C
  E --> AG
  C <--> AG
  C --> S
  AG --> S
  W --- C
  AG --> MC
  C --> MJ
  AG --> MJ
```

Trust boundaries (where STRIDE is applied): **B-1** Internet to edge, **B-2** edge to mesh, **B-3** between roles in the mesh, **B-4** agent to containers (the most dangerous: it runs code we did not write), **B-5** system to third-party APIs and downloads, **B-6** user browser to control, **B-7** contributor to repository and release pipeline.

## 2. Assets
| ID | Asset | Why it matters | Protection goal |
|---|---|---|---|
| A1 | Cluster CA keys | Whoever holds them can mint any node identity | Confidentiality, integrity |
| A2 | Node private keys (mTLS, WireGuard) | Impersonating a node | Confidentiality |
| A3 | Backup encryption keys | Decrypts all world data | Confidentiality, availability |
| A4 | User credentials, sessions, TOTP seeds, passkeys | Account takeover | Confidentiality, integrity |
| A5 | World data and backups | Users' work; irreplaceable | Integrity, availability |
| A6 | RCON passwords and console access | Command execution inside servers | Confidentiality |
| A7 | Control database (state, RBAC, leases) | Controls everything | Integrity, availability |
| A8 | Audit log | Accountability, forensics | Integrity (tamper evidence) |
| A9 | Host machines and home network | Pivot into the owner's LAN, personal data | Integrity |
| A10 | Home public IP / uplink | Availability; origin discovery | Availability |
| A11 | Source code, build and release pipeline, signing keys | Supply-chain compromise hits every user | Integrity |
| A12 | Third-party API keys (CurseForge, DNS provider) | Abuse, takeover of DNS | Confidentiality |
| A13 | Personal data (usernames, optional emails, IPs in audit log) | GDPR obligations | Confidentiality, minimisation |

## 3. Actors
| ID | Actor | Capability | Motivation |
|---|---|---|---|
| T1 | Anonymous internet scanner/bot | Automated scans, exploit kits | Opportunistic: botnets, mining |
| T2 | Griefer / DDoS-for-hire user | Floods, bot joins, rate abuse | Disruption, spite |
| T3 | Malicious player | Valid game connection, may exploit server software or plugins | Cheating, crash, RCE in game server |
| T4 | Malicious or compromised mod/modpack author | Code runs inside our containers | Malware, theft |
| T5 | Low-privilege authenticated user / moderator | Valid session, limited role | Privilege escalation |
| T6 | Malicious blueprint author | Supplies image, env, capabilities | Host escape |
| T7 | Compromised cluster node | Holds one node's keys | Lateral movement |
| T8 | Supply-chain attacker | Poisoned dependency, image, GitHub Action, stolen maintainer token | Mass compromise |
| T9 | Compromised third-party service | Poisoned API data or downloads | Injection, SSRF, malware |
| T10 | Insider / malicious or careless admin | Legitimate high privilege | Abuse, mistakes |
| T11 | Physical access (home environment) | Takes a disk or device | Data theft |
| T12 | Security researcher (benign) | Finds bugs | Disclosure, see SECURITY.md |

Out of scope (accepted): nation-state adversaries, hypervisor/hardware attacks, a fully compromised cluster owner.

## 4. Assumptions
1. The owner controls the router and can restrict forwarded ports to the edge machine.
2. Linux kernel and the container runtime are patched; kernel-level container escapes are mitigated, not eliminated.
3. Owners keep the offline CA root export safe.
4. Upstream Mojang/itzg artifacts are trusted only as far as hashes and pinned digests allow.

## 5. Risk scoring
Likelihood (L) and Impact (I) are each 1 (low), 2 (medium), 3 (high). **Risk = L x I**: 1-2 Low, 3-4 Medium, 6-9 High. Scores are initial estimates to be challenged in review.

## 6. Attack paths
STRIDE letters: **S**poofing, **T**ampering, **R**epudiation, **I**nformation disclosure, **D**enial of service, **E**levation of privilege.

| ID | Attack path (actor, asset, boundary) | STRIDE | L | I | Risk | Mitigations (sheet reference) | Residual risk / follow-up |
|---|---|---|---|---|---|---|---|
| AP-01 | T1/T2 floods the home uplink or edge (A10, B-1) | D | 3 | 2 | 6 High | Per-IP limits (nftables/conntrack), handshake validation, hidden origin, optional VPS edge (B12, A13 risk register) | Volumetric attacks cannot be absorbed: documented non-goal (A3). VPS edge is the real answer |
| AP-02 | T1 scans for exposed management ports (A7, B-1) | E | 3 | 3 | 9 High | Only edge has forwarded ports; default-deny host firewalls; no management listener on public interfaces (B2, B12) | Verified by external port scan at Phase 4 gate |
| AP-03 | T1 triggers servers to start repeatedly to exhaust RAM (A9, B-1) | D | 3 | 2 | 6 High | Wake only after valid handshake, wake rate limit and cooldown, no RAM oversubscription (B7, B8). **Spike 03 prototypes this** | Per-IP wake quotas still needed |
| AP-04 | Stolen/guessed user credentials; session hijack (A4, B-6) | S | 3 | 3 | 9 High | argon2id, TOTP/passkeys, login rate limits and lockout, session rotation, CSP, CSRF, HSTS (B12) | Phishing remains; passkeys recommended for admins |
| AP-05 | T5 escalates privileges by calling APIs directly or tampering IDs (IDOR) (A6, A7, B-6) | E | 2 | 3 | 6 High | RBAC enforced in API layer, deny by default, authorization matrix test suite (A9, B12) | Test matrix must grow with every endpoint |
| AP-06 | T3/T5 uses console to run dangerous commands, or injects into command strings (A6, A5) | E, T | 2 | 3 | 6 High | Role allowlist, dangerous commands need confirmation, output escaped and size-limited, every command audited (B11) | Allowlist review per game blueprint |
| AP-07 | T4 malicious modpack or mod escapes container to host (A9, B-4) | E | 2 | 3 | 6 High | Rootless runtime, cap_drop ALL, no-new-privileges, read-only rootfs, seccomp, resource limits, no host mounts, per-server network (B12). **Spike 01 question 4 tests hardening** | Kernel escapes remain possible; keep host patched |
| AP-08 | T4 uses the server container to attack the LAN or other servers (A9, B-4) | T, I | 2 | 3 | 6 High | Separate per-server Docker network, egress policy, host firewall deny by default | Egress filtering design to be done in Phase 2 |
| AP-09 | Malicious upload: zip-slip, zip bomb, symlink, wrong type (A9, A5, B-6) | T, D, E | 3 | 3 | 9 High | tus staging, magic-byte checks, extension allowlist, canonical paths, ratio and size limits, extraction in network-less throwaway container (B10). Fuzzing at Phase 3 | Fuzz continuously |
| AP-10 | T9/T5 abuses "download by link" for SSRF to internal services or metadata endpoints (A7, B-5) | I, E | 2 | 3 | 6 High | http(s) only, block private/loopback/link-local after DNS resolution and each redirect, redirect cap, size/time caps (B10). **Spike 02 implements a host allowlist** | DNS rebinding: resolve once and pin the IP |
| AP-11 | T9 poisons manifest or API data so a malicious jar is downloaded (A9, B-5) | T | 1 | 3 | 3 Medium | Hash verification (Mojang SHA-1, Modrinth SHA-512), pinned image digests, baseline hashes with change alerts, URL allowlist (B12). **Spike 02** | SHA-1 is weak: prefer SHA-512 sources where available |
| AP-12 | T8 poisoned Go dependency, container image or GitHub Action (A11, B-7) | T | 2 | 3 | 6 High | Minimal dependencies, govulncheck, Dependabot, dependency review, pinned digests, SBOM, signed reproducible releases (N-07, B12) | Pin Actions to commit SHAs (Phase 0 follow-up); two-person review on `.github/` |
| AP-13 | T8 steals a maintainer token or signing key (A11, B-7) | S, T | 2 | 3 | 6 High | Hardware-backed keys where possible, signed commits, branch protection, minimal token scopes, 2FA | Solo maintainer: single point of failure |
| AP-14 | T7 compromised node abuses its credentials to reach other nodes (A1, A2, B-3) | E | 2 | 3 | 6 High | Least privilege per role, short-lived certs (30 days), revocation within 1 min, per-role secrets key, WireGuard ACLs (B3, B12) | Define blast radius per role in Phase 2 |
| AP-15 | Enrollment token intercepted or reused (A1, B-3) | S | 2 | 3 | 6 High | One-time token, 15-minute expiry, CSR so private keys never leave node (B3) | Show token only once; audit log creation |
| AP-16 | T7/T11 steals backups or store disk (A3, A5) | I | 2 | 3 | 6 High | Client-side encryption; keys never on store nodes (N-08, B9) | Key backup and recovery process must be documented |
| AP-17 | T10 or malware deletes or corrupts backups (A5) | T, D | 2 | 3 | 6 High | Retention policy, offsite replica, weekly test restores, append-only audit (B9, B12) | Consider object-lock or immutable offsite copy |
| AP-18 | Split brain: two agents run the same world, corrupting it (A5, B-3) | T | 2 | 3 | 6 High | Start leases with TTL, Raft quorum with witness (B14) | Clock skew tests in chaos suite; grace period tradeoff |
| AP-19 | Audit log tampering or missing evidence (A8) | R, T | 2 | 2 | 4 Medium | Append-only, hash chain, replicated to store (N-05, B12) | Anchor chain head externally |
| AP-20 | Secret leakage via logs, images, DB or crash dumps (A4, A6, A12) | I | 3 | 3 | 9 High | No plaintext secrets, per-role encryption key outside DB, log redaction, gitleaks in CI (N-04, B12) | Redaction tests; scan test fixtures |
| AP-21 | T6 community blueprint requests excessive capabilities or a malicious image (A9) | E | 2 | 3 | 6 High | JSON schema validation, install shows image and every capability, disabled until admin approval (B5) | Admin education in docs |
| AP-22 | Old vulnerable Minecraft versions exploited (Log4Shell) (A9, B-4) | E | 2 | 3 | 6 High | Auto mitigation flags/config and UI warning (A5, B12). **Spike 02 date heuristic** | Verify the mitigation per version range |
| AP-23 | T3 malicious Java handshake or slowloris against edge/wake proxy (A10, B-1) | D | 3 | 2 | 6 High | Frame-size caps, deadlines, connection cap (B4). **Spike 03 prototypes these** | Fuzz handshake parser in Phase 4 |
| AP-24 | Wrong client IP seen by game servers, so bans and rate limits fail (A10) | S | 2 | 2 | 4 Medium | PROXY protocol from edge to servers (B4) | Prototype in Phase 4 |
| AP-25 | Personal-data retention beyond need (A13) | I | 2 | 2 | 4 Medium | Minimal data, configurable audit retention, 90-day default (A10) | DPIA-style note before 1.0 |

## 7. Highest priority work derived from this model
1. **AP-02, AP-04, AP-09, AP-20** (score 9): design reviews and tests come first in the phases that introduce them.
2. Retire the *unknowns* flagged in the table through the Phase 0 spikes: 01 (hardening, AP-07), 02 (AP-10, AP-11, AP-22), 03 (AP-03, AP-23).
3. Pin GitHub Actions to commit SHAs (AP-12).

## 8. Review process and exit criteria for this document
Phase 0 requires "threat model reviewed". Concretely:
1. Author self-review after a 1-week gap (fresh eyes catch more).
2. At least one external reader (friend, community forum, security mailing list) answers: *which attack path is missing?*
3. Every row above has a mitigation referencing a section of the architecture, or an explicit "accepted risk".
4. Findings are recorded in the PR that closes the review, and the doc version is bumped.

## 9. Change log
| Date | Version | Change |
|---|---|---|
| 2026-12-04 | 0.1 | Initial draft |
