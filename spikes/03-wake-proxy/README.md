# Spike 03: lazymc-style wake proxy

**Why:** goal G3 (idle servers stop, wake on join in under 60 s) and requirement
N-01 (wake must work with the control plane down) depend on one trick: a tiny
process that owns the public port, pretends to be a server while the real one
sleeps, and starts it when a real player tries to join.

## Questions
1. Can we parse the Java handshake safely (size limits, no over-read) and distinguish status from login?
2. Does a vanilla client show the sleeping MOTD in the server list, and the kick message on join?
3. How long from first join attempt to "joinable"? Does the player's retry work?
4. Can bytes be spliced to the backend with zero protocol knowledge after the handshake (so Forge/Fabric need no special support)?
5. *(Follow-ups, record and defer)*: PROXY protocol for real client IPs (B4), Bedrock/RakNet over UDP (Phase 7), hostname routing.

## Run (three terminals, or one with `-wake-cmd`)
```bash
go test ./spikes/03-wake-proxy
go run ./spikes/03-wake-proxy \
  -listen 127.0.0.1:25565 -backend 127.0.0.1:25570 \
  -wake-cmd "go run ./spikes/01-itzg-lifecycle -hold 15m"
```
Add `127.0.0.1:25565` in your Minecraft client. You should see the sleeping MOTD; join, get kicked, wait, join again.

## Security lessons built in
Frame-size caps, 10 s handshake deadline (slowloris), connection cap, wake only after a valid handshake, wake cooldown, wake command run **without a shell**.

## Findings (fill in)
| Question | Result |
|---|---|
| 1 | |
| 2 | Yes |
| 3 | ~30sek. |
| 4 | |

## Impact on the design
