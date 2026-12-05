# ADR-0002: Project license

- Status: Accepted (**maintainer to confirm the exact variant, see Open point**)
- Date: 2026-12-04
- Supersedes: decision D-08 in the project sheet (AGPL-3.0, "to confirm")

## Context
The maintainer chose the GNU GPL version 3. The original sheet proposed AGPL-3.0 to prevent closed hosted forks.

Key difference: the GPL's copyleft is triggered by **distribution**. Someone can run a modified GPL program as a network service and never share changes. The AGPL adds a clause that is triggered by **network interaction**. Nimbus-Systems is a web-managed service, so that gap is exactly the "closed hosted fork" scenario in the sheet.

## Decision
License the project under **GPL-3.0-or-later** (SPDX: `GPL-3.0-or-later`). Each source file starts with:

```go
// SPDX-License-Identifier: GPL-3.0-or-later
```
Contributors keep their copyright and license under the same terms (enforced via the DCO sign-off, see CONTRIBUTING).

## Consequences
- Anyone who distributes modified versions must publish the source under the GPL.
- Hosted-service forks are **not** forced to publish changes. Accepted, because commercial hosting is a non-goal (A3).
- GPL-3.0 can be combined with Apache-2.0 dependencies; it cannot be combined with GPLv2-only code.
- Changing license later requires consent of all copyright holders: decide before accepting outside contributions.

## Open point
"GVPL3" in the request was read as **GPLv3**. If AGPL-3.0 was intended, change `LICENSE`, the README badge, the SPDX headers and mark this ADR superseded. This is the cheapest moment to switch.
