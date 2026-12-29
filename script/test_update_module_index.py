import unittest

from update_module_index import render


class ModuleIndexTest(unittest.TestCase):
    def test_shared_readme_and_nested_entries(self):
        catalog = {"modules": {
            "first": [
                {"doc": "./a/README.md", "maintainer": ["bob"], "children": [
                    {"doc": "./a/README.md#notes", "maintainer": ["alice"]},
                    {"name": "undocumented"},
                ]},
            ],
            "second": [{"doc": "a/README.md", "maintainer": ["bob"]}],
        }}
        index = render(catalog)
        self.assertIn("| first | 3 | 2 | 1 |", index)
        self.assertIn("| second | 1 | 1 | 0 |", index)
        self.assertEqual(index.count("](../a/README.md)"), 1)
        self.assertIn("| alice, bob |", index)

    def test_markdown_cells_and_relative_links(self):
        entry = {"doc": "./a (b)/README.md", "maintainer": ["a|b\nc"]}
        index = render({"modules": {"sample": [entry]}})
        self.assertIn("](../a%20%28b%29/README.md)", index)
        self.assertIn(r"| a\|b c |", index)

    def test_reject_paths_outside_repository(self):
        for path in ("../outside.md", "/outside.md"):
            with self.subTest(path=path), self.assertRaises(ValueError):
                render({"modules": {"sample": [{"doc": path}]}})


if __name__ == "__main__":
    unittest.main()
