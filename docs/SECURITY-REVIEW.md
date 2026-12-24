# Authorized security review

**Decision on 2026-12-24** — Keep the verified inventory at `f12e0a7` unchanged. Use fictional evidence for the exercise below. The current software does not establish authority to review a real device. Live use remains out of scope.

[Project roadmap](ROADMAP.md) · [Implementation review](architecture.md) · [Data handling](threat-model.md)

## What decision should a reviewer be able to make?

A software owner asks whether a named application version is still supported. The security reviewer should be able to explain who requested the review, which evidence supports the answer, how current it is, who may see it and when permission ends. The owner should be able to decline or withdraw without losing access to ordinary inventory functions.

The deliverable is a dated review decision for that question. It is not a device health score. The same discipline applies to a patch claim or a backup recovery claim. Each needs separate evidence.

## Fictional review brief

| Question | Agreed for this exercise only |
| --- | --- |
| What is being reviewed? | Training laptop A, Studio Planner 2.1, publisher support only |
| Who participates? | Avery is the fictional owner. Sam is the assigned reviewer. Riley owns any follow-up work and receives only the task and due date. |
| Which information may be used? | Fictional asset alias, product, version, publisher statement reference, date and support period |
| What stays out? | Credentials, personal files, device identifiers, network details, location, unrelated software, raw inventory downloads and OT records |
| Where is the result visible? | In the exercise, only Avery and Sam see the decision. No external recipients or ARTEX transfer. |
| When does permission end? | At withdrawal or 17:00 UTC on 2026-12-24, whichever comes first. At the boundary it has ended. |
| What happens to copies? | Use the supplied fictional examples in place. Create no separate evidence copies. Any real retention or deletion rule requires an explicit decision before use. |

These names, times and permissions are test inputs. They establish no organizational policy. A person claiming ownership, an inventory sign-in or a registration approval alone does not establish review authority.

## Acceptance checklist

Each case is independent. The expected outcomes are requirements. No product test has passed these cases yet.

| ID | Exercise | Required outcome |
| --- | --- | --- |
| A1 | Present the brief without a decision, then try with a declined request. | In both cases no review occurs. No finding is created. Inventory access is unchanged. |
| A2 | Avery approves the stated purpose, fields, audience and end time. | Sam can explain the exact scope and the withdrawal option. The agreed scope is visible to Avery. |
| A3 | Add a recipient or a second purpose after approval. | The original decision does not cover the change. The additional disclosure or review stays blocked. |
| A4 | Avery withdraws during the review. Repeat at exactly 17:00 UTC without prior withdrawal. | Stop work in both cases. Record the reason and time. Do not resume on a later visit without fresh authorization. |
| A5 | Riley requests the original evidence. Another account requests the result. | Neither receives it. Riley receives only an assigned task and due date when permitted. |
| E1 | Only the application name and version are available. | Record **Unknown**. Identify the missing publisher evidence. |
| E2 | Supply a dated statement covering the exact version through a future date. | Record **Supported** for this question and date only. Cite the evidence reference and reviewer. |
| E3 | Supply a current statement confirming support ended before the review. | Record **Unsupported**. Assign an owner, action and due date. Do not infer a compromise. |
| E4 | Supply an outdated statement, a different version or conflicting statements. | Record **Unknown** with the specific reason. Preserve conflicting references and request clarification. |
| R1 | Pass the due date with no corrective evidence. | The finding remains open and is marked overdue. Acknowledging a task does not close it. |
| R2 | Supply matching corrective evidence under valid permission, then a correction invalidating it. | Record the verified closure and subsequent reopening separately. Preserve the original decision, actor, time and reason. |
| R3 | Assume a prior download exists despite the no-copy rule. Withdraw permission. | Identify outstanding copies and the responsible custodian. Never claim that withdrawal recalled a prior download. |

### How to record a result

Record the case ID, build or document revision, reviewer, time, expected result, observed result and evidence reference. Mark each case **Pass**, **Fail** or **Unverified**. A paper exercise can demonstrate a decision rule. Only observed application behavior can establish that a control works.

## Worked example

At 10:00 UTC Avery approves the fictional brief. At 10:15 Sam sees Studio Planner 2.1 in a manually supplied list, but has no publisher statement. Sam records **Unknown**, citing the list and the missing support date. The follow-up is to obtain a dated publisher statement for version 2.1. Riley receives only that task and a deadline of 15:00 UTC that day.

At 11:00 Avery withdraws. Sam stops the review and cancels the outstanding request. At 11:15 a statement arrives. Sam leaves the prior decision unchanged and does not process the new statement. Without withdrawal the same stop rule applies at 17:00. The permission state and the earlier evidence conclusion answer different questions.

## Assessment of the current build

| Area | What is verified | What remains unverified |
| --- | --- | --- |
| Permission | Inventory accounts are isolated and record changes require approval. | Authority over a device, scoped review permission, refusal and withdrawal |
| Evidence | The inventory stores manually entered fields and reviewed imports. | Source quality, freshness, contradictions and support conclusions |
| Follow-up | Maintenance reminders and record history exist. | Assigned findings, independent closure evidence and reopening history |
| Disclosure | The local preview clears selections. Full exports include all active registrations in an account. | Audience-specific access, retention enforcement and handling of previously shared copies |

**Result** — A1–A5, E1–E4 and R1–R3 remain unverified as application controls. The inventory release cannot be used as proof of any of them. The original device checkpoint and ARTEX workflow remains unimplemented.

## Decisions before any real review

The organization would need to identify the authorizing party and withdrawal process, agree on minimum fields and recipients, define acceptable evidence and freshness for each claim, and assign responsibility for retention, deletion and incident handling. Record who made each decision and when it should be reviewed. Until those questions are resolved, keep the exercise fictional and offline.
