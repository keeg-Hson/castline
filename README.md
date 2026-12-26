<p align="center">
  <img width="260" alt="Castline" src="https://github.com/user-attachments/assets/2e7aae41-df31-4d95-b889-4535737f925b" />
</p>

<h1 align="center">Castline</h1>

<p align="center">
  <a href="https://github.com/keeg-Hson/castline/blob/main/docs/inventory/go.mod"><img alt="Go 1.22 or newer" src="https://img.shields.io/badge/Go-1.22%2B-99704c" /></a>
  <a href="https://github.com/keeg-Hson/castline/issues"><img alt="Open issues" src="https://img.shields.io/github/issues/keeg-Hson/castline?color=99704c" /></a>
  <a href="https://github.com/keeg-Hson/castline/commits/main/"><img alt="Last commit" src="https://img.shields.io/github/last-commit/keeg-Hson/castline?color=99704c" /></a>
</p>

## Mission

**Castline’s mission is to make security assessment accessible, actionable and repeatable for people responsible for securing their own environments.**

Castline is the planned endpoint assessment layer for ARTEX. A tester should be able to select an endpoint or environment they’re authorized to test, define the scope and see what’s exposed. ARTEX should give them enough evidence to decide what to fix first and verify the result after they make a change.

The [project scope](docs/ROADMAP.md#product-scope) puts software assessment first. Operational technology (OT) coverage is optional.

### Original definition

> Single-use enrollment links that turn a recipient's machine into a named,
> revocable checkpoint, and feed the result into ARTEX.

— [Original Castline README, commit `14d4548`](https://github.com/keeg-Hson/castline/blob/14d4548c1c0b6e1cd410c6503a04195e027c1444/README.md#L3-L4)

The original brief describes how an endpoint joins an assessment. The mission defines what the person responsible for that endpoint should get back.

## What an assessment should tell you

| Question | What ARTEX should show |
| --- | --- |
| What was visible? | Observations and exposures within the agreed scope, including those with no confirmed weakness. |
| What needs attention? | Findings backed by evidence, with severity and an explanation of why each matters. |
| What can I fix? | Remediation guidance tied to the affected endpoint and the evidence for each finding. |
| Did the fix work? | A comparison with the previous assessment showing what changed, what remains and what could not be rechecked. |
| What’s still unknown? | Gaps in coverage, missing evidence and anything outside the assessment scope. |

An exposed service may be intentional. A useful report explains when its visibility presents a risk. If a later assessment skips that service, the finding stays unverified.

## Review an existing assessment

With Python 3.11 or newer, review a local [XCCDF 1.2 report](cmd/reassess/README.md) or compare two reports from the same system. From the repository root, substitute your existing XML file paths.

```bash
python3 cmd/reassess/reassess.py after.xml --baseline before.xml
```

The JSON summary distinguishes failed checks that now pass, regressions and gaps in coverage. This command reads files offline. It does not contact endpoints or send results to ARTEX.

## Project status

**Castline is a prototype.** The [implementation review](docs/architecture.md) documents the gap between the original brief and the current code. The full workflow from enrollment through assessment, ARTEX reporting and reassessment is unimplemented. The [12 security review cases](docs/SECURITY-REVIEW.md) remain unverified in software.

[Castline Inventory](docs/inventory/README.md) is the only verified build. It’s a separate local demo for fictional records, including manually entered OT details. Its links open local accounts. Revoking a record changes stored data only. The demo does not assess endpoints, connect to industrial equipment or send findings to ARTEX.

[Architecture](ARCHITECTURE.md) · [Roadmap](docs/ROADMAP.md) · [Runbook](docs/runbook.md)

## Inventory demo

On Fedora, install Go 1.22 or newer, GCC and Git. From the repository root, start a temporary dashboard on an available local port.

```bash
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go run ./cmd/dashboard -port 0
```

Open the full **Cedar** link printed in the terminal on this computer. Keep both account links private. They expire after 15 minutes.

1. Choose a sample item, review its details and approve it.
2. Open **Registered**, select the item and revoke its registration.
3. Check **Account history** for both events. Open **Birch** in a second tab to confirm the change stayed in Cedar.

Press **Ctrl+C** to stop the demo and remove temporary records. To keep records between sessions, use [saved mode](docs/inventory/README.md#keep-records-across-restarts).

## Inventory verification

The **v0.7.0-rc.1** inventory candidate passed its [Fedora build checks](docs/BUILD.md) at [`f12e0a7`](https://github.com/keeg-Hson/castline/commit/f12e0a7). Those checks covered 56 Go tests with race detection, five recovery tests, Chromium workflows and the archive checksum. The [inventory feature set](docs/inventory/ROADMAP.md) is frozen at this local build.

See the [architecture overview](ARCHITECTURE.md) for how the inventory and root prototype differ.
