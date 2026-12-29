"""Check literal Make targets in the top-level guides without running Make."""

import re
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
RULE = re.compile(r"^([\w.-]+(?:[ \t]+[\w.-]+)*):(?!=)", re.MULTILINE)
EXAMPLE = re.compile(r"(?:^\s*(?:\$ )?|`+)make[ \t]+([\w][\w.-]*)(?=[\s`;&|]|$)")


def declared_targets(root):
    main = (root / "Makefile").read_text(encoding="utf-8")
    sources = [main]
    for path in re.findall(r"^include[ \t]+(make/[\w.-]+)", main, re.MULTILINE):
        sources.append((root / path).read_text(encoding="utf-8"))
    targets = set()
    for source in sources:
        for rule in RULE.findall(source):
            targets.update(rule.split())
    targets.discard(".PHONY")
    return targets


class DocumentationTargetsTest(unittest.TestCase):
    def test_make_examples(self):
        targets = declared_targets(ROOT)
        for guide in ("README.md", "CONTRIBUTING.md"):
            lines = (ROOT / guide).read_text(encoding="utf-8").splitlines()
            for number, line in enumerate(lines, 1):
                for target in EXAMPLE.findall(line):
                    with self.subTest(guide=guide, line=number, target=target):
                        self.assertIn(target, targets, f"unknown Make target {target!r}")


if __name__ == "__main__":
    unittest.main()
