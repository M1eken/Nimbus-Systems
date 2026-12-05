# Spikes (throwaway experiments)

A **spike** is a short, time-boxed experiment that answers a technical question
by building the smallest thing that could possibly work (term from Extreme
Programming / Agile). The output is **knowledge**, not production code.

Rules:
1. Each spike has a README with its questions, how to run it, and a *Findings* table. The findings are the deliverable.
2. Time-box: roughly one weekend each. Stop when the questions are answered, even if the code is ugly.
3. Spike code is never imported by `internal/`. If an idea is good, rewrite it properly with tests in Phase 1+.
4. If a spike disproves a design assumption, write an ADR in `docs/adr/` and update the architecture.
5. Spikes are excluded from lint and format checks but still compile, vet and test in CI.

| Spike | Risk it retires | Sheet reference |
|---|---|---|
| [01-itzg-lifecycle](01-itzg-lifecycle) | Can Go drive the container engine rootless? | D-02, B4 |
| [02-mojang-manifest](02-mojang-manifest) | Can we resolve and verify any MC version? | F-01, B12 |
| [03-wake-proxy](03-wake-proxy) | Can a tiny proxy wake servers on join? | G3, F-09, N-01 |
