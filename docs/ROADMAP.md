# Castline project roadmap

Updated 2026-12-24 · [Project overview](../README.md) · [Inventory milestones](inventory/ROADMAP.md) · [Verification results](BUILD.md)

## Product scope

Castline is a penetration testing project. The tester chooses endpoints within an authorized engagement. The question Castline should answer for each endpoint is **what information does it expose, and what evidence indicates a vulnerability?** An observation alone does not establish a vulnerability.

Software assessment is the primary use case. Operational technology (OT) is an optional layer. The original brief calls for a single-use invitation, a named and revocable device checkpoint, and assessment results available in ARTEX. Permission to assess one endpoint does not extend to surrounding systems.

## What counts as progress

A change belongs to the core product when it directly supports the agreed assessment purpose. Describe the requirement it serves, the behavior that changed and the evidence for that claim. If a requirement cannot be addressed, record the gap and discuss it with the maintainer before changing direction.

The [root application](architecture.md) has no verified end-to-end assessment or ARTEX reporting workflow. The [local inventory](inventory/README.md) is frozen at v0.7.0-rc.1 (`f12e0a7`). Its tests cover fictional records. Approving a record cannot demonstrate enrollment, revoking a record cannot demonstrate withdrawal of device access, and manually entered OT details cannot demonstrate an OT assessment.

## Supporting material

The [twelve security review cases](SECURITY-REVIEW.md) are an offline exercise about authorization, evidence and follow-up. All twelve remain unverified in software. They do not define the product backlog or establish MVP readiness.

## Decisions still open

- Who can authorize a review, who can withdraw it and what happens to previously retained evidence?
- Which fields are necessary for each audience? How should existing downloads be handled?
- What evidence qualifies as current for software, hardware and OT records? Who can approve an exception?

ARTEX is part of the original objective. No external integration is implemented or scheduled. A future proposal would need a documented purpose, a data-sharing agreement and a separate privacy and security review. This roadmap excludes deceptive enrollment, covert surveillance and access to surrounding networks. The inventory demo supports descriptive OT fields only.
