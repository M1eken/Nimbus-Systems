# Spike 01: itzg container lifecycle from Go

**Why this spike exists:** the whole agent design (B4) rests on one assumption:
a Go program can create, start, health-check, gracefully stop and remove an
`itzg/minecraft-server` container through a container engine API, rootless.
If that is hard or flaky, the architecture must change *now*, not in Phase 2.

## Questions
1. Does the Docker-compatible API on **rootless Podman** (Fedora default) behave the same as Docker for create/start/stop/remove?
2. Can readiness be detected reliably (image HEALTHCHECK vs. TCP dial)? How long does it take (feeds goal G1/G3)?
3. Does `stop` with SIGTERM give a graceful save, and how long does it take?
4. Can the container run hardened (`cap_drop ALL`, non-root user, read-only rootfs) as required by B12? *(Not attempted here: try it as a follow-up and record the result.)*

## Run (Fedora)
```bash
systemctl --user enable --now podman.socket
go run ./spikes/01-itzg-lifecycle                      # uses $XDG_RUNTIME_DIR/podman/podman.sock
go run ./spikes/01-itzg-lifecycle -version 1.21.4 -hold 30s
# Docker instead: -socket /var/run/docker.sock
```
Then join with a Minecraft client at `127.0.0.1:25570` while it holds.

## Findings (fill in, this is the deliverable)
| Question | Result | Evidence (timings, logs) |
|---|---|---|
| 1 | | |
| 2 | | |
| 3 | | |
| 4 | | |

## Impact on the design
<!-- Which parts of B4/B6/B12 change? Open an ADR if a decision changes. -->
