import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

import reassess


def fixture(hour, states, override=""):
    rows = "".join(
        f'<rule-result idref="{key}" severity="medium"><result>{state}</result>'
        f'{override}</rule-result>' for key, state in states)
    return f"""<Benchmark xmlns="http://checklists.nist.gov/xccdf/1.2" id="lab">
    <version>1</version><Rule id="a"><title>Policy A</title></Rule>
    <TestResult id="report" end-time="2026-12-26T{hour}:00:00+00:00">
    <profile idref="default"/><target>lab01</target>
    <set-value idref="setting">private-value</set-value>{rows}
    </TestResult></Benchmark>"""


class ReviewTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.before = Path(tmp.name) / "before.xml"
        self.after = Path(tmp.name) / "after.xml"
        self.before.write_text(fixture("10", [("a", "fail"), ("b", "pass"),
                                              ("c", "fail"), ("d", "fail")]))
        self.after.write_text(fixture("11", [("a", "pass"), ("b", "fail"),
                                             ("c", "fail"), ("e", "fail")]))

    def test_cli(self):
        output = subprocess.check_output([sys.executable, reassess.__file__, self.after])
        self.assertNotIn(b"private-value", output)
        data = json.loads(output)
        self.assertEqual(data["summary"], {"passing": 1, "failing": 3})
        self.assertEqual(data["rules"][0]["current"]["title"], "Policy A")
        self.assertEqual(len(data["current"]["sha256"]), 64)

    def test_transitions_and_missing_rule(self):
        rows = reassess.review(self.after, self.before)["rules"]
        self.assertEqual([r["status"] for r in rows],
                         ["fail_to_pass", "regressed", "still_failing",
                          "unverified", "failing"])
        self.assertIsNone(rows[3]["current"])

    def test_coverage(self):
        for state in reassess.STATES - {"pass", "fail"}:
            with self.subTest(state=state):
                self.after.write_text(fixture("11", [("a", state)]))
                row = reassess.review(self.after, self.before)["rules"][0]
                self.assertEqual(row["status"], "unverified")
                self.assertEqual(row["current"]["result"], state)

    def test_overrides(self):
        self.after.write_text(fixture("11", [("a", "pass")], "<override/>"))
        self.assertEqual(reassess.review(self.after, self.before)["rules"][0]["status"],
                         "unverified")

    def test_comparability(self):
        raw = self.after.read_text()
        for key, replacement in [("lab01", "lab02"), ("default", "strict"),
                                 ("private-value", "changed"), ("<version>1", "<version>2"),
                                 ('id="lab"', 'id="other"')]:
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "differ"):
                self.after.write_text(raw.replace(key, replacement))
                reassess.review(self.after, self.before)

    def test_rule_revision(self):
        raw = self.after.read_text().replace('<rule-result ', '<rule-result version="2" ')
        self.after.write_text(raw)
        row = reassess.review(self.after, self.before)["rules"][0]
        self.assertEqual(row["status"], "review_change")

    def test_chronology(self):
        for current in [self.before, self.after]:
            with self.assertRaisesRegex(ValueError, "precede"):
                reassess.review(current, self.after)

    def test_reject_ambiguous_or_unsafe_xml(self):
        raw = self.after.read_text()
        for data in ["<!DOCTYPE Benchmark>" + raw, raw.replace("+00:00", ""),
                     fixture("11", [("a", "pass"), ("a", "fail")]),
                     fixture("11", []), fixture("11", [("a", "invalid")]),
                     raw.replace("</Benchmark>", "<TestResult/></Benchmark>")]:
            with self.subTest(data=data[:24]), self.assertRaises(ValueError):
                self.after.write_text(data)
                reassess.load(self.after)
