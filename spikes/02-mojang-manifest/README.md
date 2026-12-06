# Spike 02: Mojang manifest parsing

Requirement F-01 (every release *and snapshot*) depends on Mojang's
undocumented-but-stable version manifest. We must know its shape, size, edge
cases (old versions without server jars) and how to verify downloads (N-07, B12).

## Questions
1. Can we parse `version_manifest_v2.json` robustly and quickly? How big is it?
2. Which versions lack a `server` download? Which `javaVersion` does each need (decides the container's Java)?
3. Is a date-based Log4Shell heuristic good enough, or do we need an explicit version list?
4. Does hash verification of the streamed jar work (Mojang publishes SHA-1)?

## Run
```bash
go test ./spikes/02-mojang-manifest                 # offline, uses a fixture
go run ./spikes/02-mojang-manifest                  # live: latest release
go run ./spikes/02-mojang-manifest -id 1.16.5 -verify
```

## Security lessons built in (read the code)
- Size-limited decoding (never trust remote size).
- URL allowlist (https, `*.mojang.com`) applied to **every URL found in remote data and every redirect**: this is the SSRF defence from B10 in miniature.
- Hash verification while streaming, nothing written to disk before it passes.

## Findings (fill in)
| Question | Result |
|---|---|
| 1 | java 8 (jre-legacy); server jar 37962360 bytes (37.96MB) <br> java 25 (java-runtime-epsilon); server jar 62294556 bytes |
| 2 | |
| 3 | Good enough |
| 4 | jar hash verified |

