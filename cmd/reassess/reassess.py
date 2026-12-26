"""Review existing XCCDF 1.2 results offline. No endpoint access."""
import argparse
import hashlib
import json
import sys
import xml.etree.ElementTree as ET
from collections import Counter
from datetime import datetime, timezone
from pathlib import Path

NS = "{http://checklists.nist.gov/xccdf/1.2}"
LIMIT = 32 * 1024 * 1024
STATES = {"pass", "fail", "error", "unknown", "notapplicable", "notchecked",
          "notselected", "informational", "fixed"}


class ReportTree(ET.TreeBuilder):
    def doctype(self, *args):
        raise ValueError("DOCTYPE is not supported")


def one(parent, name):
    matches = parent.findall(NS + name)
    if len(matches) != 1:
        raise ValueError(f"expected exactly one {name}")
    return matches[0]


def required(value, field):
    if not value or not value.strip():
        raise ValueError(f"missing {field}")
    return value.strip()


def load(path):
    with path.open("rb") as stream:
        data = stream.read(LIMIT + 1)
    if len(data) > LIMIT:
        raise ValueError("report exceeds 32 MiB")
    root = ET.fromstring(data, parser=ET.XMLParser(target=ReportTree()))
    if root.tag != NS + "Benchmark":
        raise ValueError("expected an XCCDF 1.2 Benchmark")
    result = one(root, "TestResult")
    end = datetime.fromisoformat(required(result.get("end-time"), "end-time"))
    if end.tzinfo is None:
        raise ValueError("end-time needs a UTC offset")
    titles = {rule.get("id"): rule.findtext(NS + "title", "").strip()
              for rule in root.iter(NS + "Rule")}
    rules = {}
    for row in result.findall(NS + "rule-result"):
        key = required(row.get("idref"), "rule idref")
        state = required(one(row, "result").text, "result")
        if state not in STATES:
            raise ValueError("unknown XCCDF result")
        if key in rules:
            raise ValueError("multiple results per rule are not supported")
        rules[key] = dict(result=state, title=titles.get(key, ""),
                          severity=row.get("severity", "unknown"),
                          overridden=row.find(NS + "override") is not None,
                          version=row.get("version"))
    if not rules:
        raise ValueError("report contains no rule results")
    scope = dict(target=required(one(result, "target").text, "target"),
                 profile=required(one(result, "profile").get("idref"), "profile"),
                 benchmark=required(root.get("id"), "benchmark id"),
                 version=required(one(root, "version").text, "benchmark version"))
    # Compare recorded settings without copying their values to the output.
    settings = sorted((required(v.get("idref"), "set-value idref"), v.text or "")
                      for v in result.findall(NS + "set-value"))
    evidence = dict(end=end.astimezone(timezone.utc).isoformat(),
                    sha256=hashlib.sha256(data).hexdigest(),
                    counts=dict(Counter(r["result"] for r in rules.values())))
    return scope, settings, evidence, rules


def classify(old, new):
    if not new or new["overridden"]:
        return "unverified"
    if old and (old["overridden"] or old["version"] != new["version"]):
        return "review_change"
    if new["result"] == "fail":
        if old and old["result"] == "fail":
            return "still_failing"
        if old and old["result"] == "pass":
            return "regressed"
        return "failing"
    if new["result"] == "pass":
        if old and old["result"] == "fail":
            return "fail_to_pass"
        return "passing"
    return "unverified"


def review(current, baseline=None):
    scope, settings, evidence, rules = load(current)
    previous, prior = None, {}
    if baseline:
        earlier, values, previous, prior = load(baseline)
        if earlier != scope or values != settings:
            raise ValueError("target, profile, benchmark or settings differ")
        if datetime.fromisoformat(previous["end"]) >= datetime.fromisoformat(evidence["end"]):
            raise ValueError("baseline must precede current report")
    rows = []
    for key in sorted(rules.keys() | prior.keys()):
        old, new = prior.get(key), rules.get(key)
        rows.append(dict(rule=key, before=old, current=new,
                         status=classify(old, new)))
    return dict(scope=scope, baseline=previous, current=evidence,
                summary=dict(Counter(row["status"] for row in rows)), rules=rows)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("current", type=Path)
    parser.add_argument("--baseline", type=Path)
    args = parser.parse_args()
    try:
        report = review(args.current, args.baseline)
    except (ValueError, OSError, OverflowError, LookupError, ET.ParseError) as exc:
        parser.error(ascii(str(exc)))
    json.dump(report, sys.stdout, indent=2)
    print()


if __name__ == "__main__":
    main()
