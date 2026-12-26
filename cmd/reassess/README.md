# Review existing compliance results

Use this command to answer a specific remediation question. Did a previously failing policy check pass when it was repeated? A change in a compliance check alone cannot establish that a vulnerability was fixed.

## Input

Use trusted local [XCCDF 1.2](https://nvlpubs.nist.gov/nistpubs/Legacy/IR/nistir7275r4.pdf) results XML such as a compatible OpenSCAP results export. The reader accepts a Benchmark with an ID, one version and one TestResult. It requires a target, profile reference, end time with UTC offset and at least one rule result. Each rule ID may occur only once. Files are limited to 32 MiB. HTML, ARF wrappers, standalone TestResult files, DTDs and multi-instance rules are unsupported.

Run from the repository root with Python 3.11 or newer. Replace the paths with files already on your computer.

```bash
python3 cmd/reassess/reassess.py "$HOME/reports/after.xml"
python3 cmd/reassess/reassess.py "$HOME/reports/after.xml" --baseline "$HOME/reports/before.xml"
```

JSON goes to standard output. A successful comparison exits with zero even when checks fail. An invalid input or incompatible pair exits with status 2. Treat the output as sensitive because it includes the target, policy identifiers and check outcomes. The command does not upload files or execute remediation instructions from XML.

## Interpreting the comparison

Start with `summary`, then look up each rule in `rules`. The report includes the source timestamps and SHA-256 digests for reference. Confirm independently that the reports describe the same machine and policy. Matching labels and hashes of individual files do not authenticate their source.

| Status | Interpretation |
| --- | --- |
| `fail_to_pass` | A failure became a recorded pass. Check that the policy and system are still comparable. |
| `regressed` | A pass became a failure. |
| `still_failing` | Both reports show a failure. |
| `failing`, `passing` | Current outcome without a confirmed transition. |
| `unverified` | No current rule, an override or a result other than pass or fail. Inspect the raw outcome, including fixed, skipped or error states. |
| `review_change` | The earlier result was overridden or the rule revision changed. Review the two outcomes manually. |

The baseline must be older. Comparisons require matching target, benchmark ID and version, profile ID and recorded set-values. Other policy differences may be invisible to the reader. This is a limited parser, not a schema validator. The JSON is local to Castline and has no verified ARTEX compatibility.

## Verification

Run `python3 -B -m unittest discover -s cmd/reassess -v`. The suite generates small XML fixtures. To verify a real export, compare the target, timestamps and rule counts against the original reports, then check an individual changed rule in both files. Treat missing rules as coverage gaps.
