# Castline project roadmap

Updated 2026-12-24 · [Project overview](../README.md) · [Inventory milestones](inventory/ROADMAP.md) · [Verification results](BUILD.md)

## Intended use and current gap

The intended user is a security team working with an authorized device owner. The team wants to associate approved security information with a named device, review that information in ARTEX and know when access has ended. The owner should understand the scope and have a clear way to stop participation. This use case remains unimplemented.

The original brief described a single-use invitation, a named and revocable device checkpoint, and a result visible in ARTEX. The root prototype has no working end-to-end implementation of that brief. The [implementation review](architecture.md) records what exists.

The verified deliverable is the separate local inventory at `f12e0a7` (v0.7.0-rc.1). It manages fictional records. A saved record represents a statement entered by a user. It cannot establish that a device exists, is online, or is compliant.

## Authorized review requirements

The [review brief and twelve acceptance cases](SECURITY-REVIEW.md) define the first exercise. The inventory feature set is frozen at v0.7.0-rc.1. The criteria are documented and remain unverified in software.

Help asset owners identify and resolve security issues on systems they are authorized to manage. Start with a human review of fictional evidence. Keep the inventory stable while the scope, audience and data handling are decided. These review exercises would support a security team. Completing them would still leave the original device and ARTEX workflow unimplemented. They have no release dates.

| Milestone | What the user can do | Evidence needed to close it |
| --- | --- | --- |
| 1. Agree on scope | See who owns the review, its purpose, permitted fields, recipients and retention period. Decline or withdraw permission. | Walk through approval, refusal, expiry and withdrawal using fictional cases. Verify that a record or link alone grants no access. |
| 2. Review security posture offline | Review manually supplied patch status, supported software versions and backup evidence. See the source and date of each claim. | Demonstrate current, stale, conflicting and missing evidence. Missing information stays unknown. A reviewer can correct a mistake without erasing the original decision. |
| 3. Track remediation | Assign a finding to an owner, schedule a review and record evidence for closure. | Show an overdue finding, a verified closure and a reopened finding. Confirm separation between accounts and check what appears in reports. |
| 4. Evaluate a managed deployment | Decide whether the local model meets an organization's requirements. | Document the authorization process, user-visible notices, identity and access controls, retention and deletion policy, audit requirements and incident response responsibilities. Record a go or no-go decision. |

### First review exercise

Use the [worked example](SECURITY-REVIEW.md#worked-example) to distinguish missing support evidence from expired permission. Compare the result with the [current build assessment](SECURITY-REVIEW.md#assessment-of-the-current-build) before drawing a conclusion about readiness.

## Decisions still open

- Who can authorize a review, who can withdraw it and what happens to previously retained evidence?
- Which fields are necessary for each audience? How should existing downloads be handled?
- What evidence qualifies as current for software, hardware and OT records? Who can approve an exception?

ARTEX is part of the original objective. No external integration is implemented or scheduled. A future proposal would need a documented purpose, a data-sharing agreement and a separate privacy and security review. This roadmap excludes deceptive enrollment, covert surveillance and access to surrounding networks. OT remains descriptive and offline.
