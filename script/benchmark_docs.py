"""Benchmark the local documentation pipeline with the checked-in data.

Each operation processes the entire input once. Catalog loading includes
file I/O. Table conversion and maintainer updates use preloaded inputs and
exclude Git history, subprocesses and writes. Compare runs on the same
machine with the same Python version and input sizes.
"""

import argparse
import statistics
import timeit

from update_module_maintainers import load_module_docs, repo_root, update_readme_content
from update_vul_table import convert_table_row, extract_module_tables_from_vul_readme


def workloads(root):
    catalog = root / "modules.json"
    docs = load_module_docs(catalog)
    readmes = [(root / path).read_text(encoding="utf-8") for path in docs]
    tables = extract_module_tables_from_vul_readme(root / "vul" / "README.md")
    rows = [row for _, table in tables for row in table]
    if not readmes or not rows:
        raise ValueError("expected module READMEs and table rows")

    def convert_rows():
        for row in rows:
            convert_table_row(row)

    def update_maintainers():
        for content in readmes:
            update_readme_content(content, ["alice", "bob"])

    return [
        ("load catalog", f"{len(docs)} document paths", lambda: load_module_docs(catalog)),
        ("convert tables", f"{len(rows)} rows", convert_rows),
        ("update front matter", f"{len(readmes)} READMEs", update_maintainers),
    ]


def positive(value):
    n = int(value)
    if n < 1:
        raise argparse.ArgumentTypeError("expected a positive integer")
    return n


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repeat", type=positive, default=5, help="samples per task (default 5)")
    parser.add_argument("--number", type=positive, default=10, help="operations per sample (default 10)")
    args = parser.parse_args()
    print(f"{args.repeat} samples of {args.number} operations per task")
    print(f"{'Task':<22} {'Input':<22} {'Median ms/op':>12} {'Min ms/op':>12}")
    for name, size, task in workloads(repo_root()):
        task()  # Warm up caches before collecting samples.
        samples = timeit.repeat(task, repeat=args.repeat, number=args.number)
        ms = [elapsed * 1000 / args.number for elapsed in samples]
        print(f"{name:<22} {size:<22} {statistics.median(ms):12.3f} {min(ms):12.3f}")


if __name__ == "__main__":
    main()
