# Phase 0 guide: from empty folder to a professional project

Audience: an absolute beginner on Fedora Linux. Every step has **Do** (commands) and **Why** (the reasoning and the industry standard behind it). Do the steps in order. Budget: 3-4 weeks part-time, per the roadmap; the technical work is a few weekends, the rest is learning and review.

Conventions: `$` = run in a terminal. `<...>` = replace with your value.

---
## Step 1. Install the toolchain (Fedora)
**Do**
```bash
$ sudo dnf install -y git gh golang podman make openssh-clients
$ go version && podman --version && git --version && gh --version
# Go tools live in ~/go/bin; put that on PATH permanently:
$ echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc && source ~/.bashrc
$ go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
$ go install golang.org/x/vuln/cmd/govulncheck@latest
$ golangci-lint --version && govulncheck -version
```
**Why**
- *Git* is version control: a complete, tamper-evident history of every change. *gh* is GitHub's command-line client. *Podman* is Fedora's rootless container engine (no root daemon: matches our security rule "rootless containers", B12). *make* gives one memorable command (`make check`) for everything.
- A **linter** reads code without running it and flags bugs and bad patterns. **govulncheck** is the Go team's official scanner: it checks your dependencies *and whether your code actually calls the vulnerable function*, so it produces far fewer false alarms than naive version matching.

## Step 2. Git identity and signed commits
**Do**
```bash
$ git config --global user.name  "<Your Name>"
# GitHub lets you hide your real email behind a noreply address:
# GitHub > Settings > Emails > tick "Keep my email addresses private", then copy the
# address shaped like 12345678+M1eken@users.noreply.github.com
$ git config --global user.email "<your-noreply-address>"
$ git config --global init.defaultBranch main

# Create a dedicated signing key (SSH signing is simpler than GPG for beginners)
$ ssh-keygen -t ed25519 -C "nimbus-signing" -f ~/.ssh/id_ed25519_signing
$ git config --global gpg.format ssh
$ git config --global user.signingkey ~/.ssh/id_ed25519_signing.pub
$ git config --global commit.gpgsign true
$ git config --global tag.gpgsign true

# Let git verify signatures locally
$ mkdir -p ~/.config/git
$ echo "$(git config user.email) $(cat ~/.ssh/id_ed25519_signing.pub)" > ~/.config/git/allowed_signers
$ git config --global gpg.ssh.allowedSignersFile ~/.config/git/allowed_signers

# Log in to GitHub and register the key as a *signing* key
$ gh auth login            # choose GitHub.com, SSH, authenticate in browser
$ gh auth refresh -h github.com -s admin:ssh_signing_key
$ gh ssh-key add ~/.ssh/id_ed25519_signing.pub --type signing --title "fedora-dev-signing"
```
**Why**
- Anyone can type any name into `git config user.name`. A **cryptographic signature** proves the commit really came from the holder of the private key; GitHub then shows **Verified**. In supply-chain security (SLSA, OpenSSF Scorecard) this is a baseline control.
- Protect the private key with a passphrase (ssh-keygen asks). Never commit it (`.gitignore` already blocks `*.key` and `*.pem`; the CI secret scan is the safety net).
- Later, GPG or hardware keys (YubiKey) are stronger options; SSH signing is a pragmatic start.

## Step 3. Create the repository
**Do**
```bash
$ mkdir -p ~/dev && cd ~/dev
$ unzip ~/Downloads/Nimbus-Systems-phase0.zip && cd Nimbus-Systems
$ curl -fsSL https://www.gnu.org/licenses/gpl-3.0.txt -o LICENSE   # official license text, unmodified
$ git init -b main
$ make fmt                      # the spike code was written without a compiler: let gofmt normalise it
$ make check                    # see Step 6 if anything fails
$ gh repo create M1eken/Nimbus-Systems --public \
    --description "Fault-tolerant Minecraft server fleet manager for home hardware" --source . --remote origin
$ git add -A
$ git commit -s -m "chore: initial project scaffold"
$ git push -u origin main
$ git log --show-signature -1   # expect: Good "git" signature
```
**Why**
- Never edit the license text; copy the official one. GitHub detects the license by matching the file, and tools like SBOM generators read it.
- `-s` adds the DCO `Signed-off-by` line; the signature (`gpgsign`) is automatic. They are different (see CONTRIBUTING section 4).
- The **repository layout** is a Go community convention: `cmd/` holds entry points, `internal/` holds code the compiler *prevents* other projects from importing (so you can refactor freely), `docs/` holds documentation. The sheet's A12 layout is already in place.
- Public from day one is deliberate: free CI minutes, free security scanning, and open-source credibility. Be sure no secret is ever committed; you cannot truly delete something from a public history.

## Step 4. Protect `main` with a ruleset
**Do** (GitHub web UI: repo > Settings > Rules > Rulesets > New branch ruleset)
- Name `protect-main`, enforcement **Active**, target default branch.
- Enable: *Restrict deletions*, *Block force pushes*, *Require signed commits*, *Require a pull request before merging* (approvals: 0 while you are the only maintainer), *Require status checks to pass* and add: `Build and test`, `Lint`, `Vulnerability scan (govulncheck)`, `Secret scan (gitleaks)`, `analyze` (CodeQL). *Require linear history* is also recommended.
- Do **not** add yourself as a bypass actor.

**Why**
- Industry rule: *nobody, including the owner, changes the main branch without passing automated checks*. Mistakes and stolen tokens then cannot silently alter released code.
- The project sheet asks for two reviewers on sensitive code. A solo maintainer cannot approve their own PR, so 0 approvals is a *temporary, honest* setting; raise it when a second maintainer joins. `CODEOWNERS` is already in place for that day.
- Check names appear in the list only after CI has run once (Step 6); come back to finish this step.

## Step 5. Turn on GitHub's security features
**Do** (Settings > Code security): enable **Private vulnerability reporting**, **Dependency graph**, **Dependabot alerts and security updates**, **Secret scanning** and **Push protection**, **Code scanning** (CodeQL is already configured by workflow).
**Why:** these are free for public repos and cover three of the most common failure modes: leaked credentials, vulnerable dependencies, and unreported bugs (SECURITY.md points researchers to the private reporting form).

## Step 6. Make CI pass and understand it
**Do**
```bash
$ make check
```
Fix whatever it reports, then push through a pull request (this is how *all* later work flows):
```bash
$ git switch -c docs/coc-contact
# edit CODE_OF_CONDUCT.md: replace the <ENFORCEMENT-CONTACT ...> placeholder
$ git commit -am "docs: set code of conduct enforcement contact" -s
$ git push -u origin docs/coc-contact
$ gh pr create --fill
$ gh pr checks --watch
$ gh pr merge --squash --delete-branch     # after checks are green
```
Note: if your ruleset already blocks direct pushes, the first scaffold commit must go in *before* enabling it (Step 3 then Step 4), as in this order.

**Why each CI job exists** (`.github/workflows/`)
| Job | Catches | Term |
|---|---|---|
| Build and test | compile errors, logic bugs, data races (`-race`) | CI basics |
| Lint | bugs and style via `golangci-lint` (includes `gosec`) | static analysis |
| CodeQL | deep security patterns by query | **SAST** (static application security testing) |
| govulncheck, dependency review, Dependabot | known-vulnerable libraries | **SCA** (software composition analysis) |
| gitleaks | passwords and keys in commits | secret scanning |

Other standards you are now following: workflow `permissions: contents: read` (least privilege for the CI token), concurrency cancellation (saves minutes), and one `make check` shared by developers and CI.

**Follow-up (supply chain hardening):** version tags such as `actions/checkout@v4` can be re-pointed by whoever controls that repo. The stricter standard is pinning to a full commit SHA. Run `go install github.com/suzuki-shunsuke/pinact/cmd/pinact@latest && pinact run`, or let Dependabot propose SHA updates. Also verify the action versions in `ci.yml` are still current; they were written from memory.

## Step 7. Issue and PR templates
They are already installed (`.github/ISSUE_TEMPLATE/*.yml`, `PULL_REQUEST_TEMPLATE.md`). Open the repo's *New issue* page to see the forms. **Why:** structured reports save maintainers hours of back-and-forth; `blank_issues_enabled: false` plus the security contact link routes vulnerability reports away from public view.

## Step 8. The threat model
Read [threat-model.md](threat-model.md) top to bottom once. Then:
1. Pick 3 attack paths and, without looking, write how you would attack them. Compare with the mitigations. (This is how you learn to think like an attacker.)
2. Wait a week, reread, and edit. Ask one other person to find a missing path.
3. Bump the version number in the document and merge via PR.
**Why:** the exit criterion is "threat model reviewed". Review = a second set of eyes, not just writing it.

## Step 9. The three spikes
You develop all roles on one machine, so the spikes run on localhost. Time-box each to a weekend. After each, fill in its *Findings* table: that is the deliverable.

### Spike 01: container lifecycle
```bash
$ systemctl --user enable --now podman.socket
$ ls $XDG_RUNTIME_DIR/podman/podman.sock
$ go run ./spikes/01-itzg-lifecycle -version 1.21.4 -hold 60s
```
Join `127.0.0.1:25570` from a Minecraft client while it holds. Look at the printed timings (pull/create/start/ready/stop). Follow-up experiment: add `User: "1000:1000"`, `CapDrop: ["ALL"]` and a read-only root filesystem to the create request and record what breaks; that answers hardening question 4.

### Spike 02: manifest
```bash
$ go test ./spikes/02-mojang-manifest
$ go run ./spikes/02-mojang-manifest
$ go run ./spikes/02-mojang-manifest -id 1.16.5 -verify
```
Record: manifest size, how many versions lack a server jar, which Java versions are needed.

### Spike 03: wake proxy
```bash
$ go test ./spikes/03-wake-proxy
$ go run ./spikes/03-wake-proxy -wake-cmd "go run ./spikes/01-itzg-lifecycle -hold 15m"
```
Add `127.0.0.1:25565` in your Minecraft client: sleeping MOTD, join (kicked, server starts), retry after the server is ready. Record time-to-joinable.

**Why spikes first:** the riskiest assumptions are tested while changing the design is still free (Agile term: *spike*; also "tracer bullet" in *The Pragmatic Programmer*). The spike code is intentionally excluded from lint rules but still compiles and is tested in CI.

Caveat: the spike code was written without access to a Go compiler. Expect to fix a typo or two; that is normal, and it is exactly what `make check` is for.

## Step 10. Close the gate
Work through [phase-0-exit-checklist.md](phase-0-exit-checklist.md), tick each box with a link, tag the commit: `git tag -s phase-0-complete -m "Phase 0 gate passed" && git push --tags`.

---
## How this maps to developing on one PC
Roles are just processes, so on Fedora you can run control, agent, edge, store and witness side by side, on different localhost ports or in separate containers and network namespaces. The sheet's integration test level ("full cluster in containers, virtual nodes") formalises this. When the real hardware arrives, you enroll it with `nimbusctl join`; nothing in the code depends on the roles sharing a machine. Keep that rule from the start: **roles talk only over network APIs, never shared files or memory.**

## Glossary
**CI** continuous integration, automated build and test on every change. **SAST** static analysis of your own code. **SCA** scanning third-party dependencies. **SBOM** software bill of materials, a list of every component in a release. **ADR** architecture decision record. **DCO** developer certificate of origin. **Spike** time-boxed experiment. **STRIDE** mnemonic for threat categories. **Trunk-based development** short-lived branches merged to `main` frequently. **Least privilege** give each component only the access it needs.
