#!/usr/bin/env python3
"""Print the Go packages assigned to one job in the fixed test matrix."""

import argparse
import re
import subprocess
import sys
from pathlib import Path

# Replay suites are in qa/replay/ and in the replay folder of a product, such as
# products/volume/replay/ and its theme sub-folders.
REPLAY_PACKAGE = re.compile(r"/qa/replay/|/products/[^/]+/replay(/|$)")


def load_packages():
    # Let Go handle build constraints and ignored directories when discovering tests.
    template = (
        "{{.ImportPath}} "
        "{{if or .TestGoFiles .XTestGoFiles}}test{{else}}none{{end}} {{.Dir}}"
    )
    output = subprocess.check_output(["go", "list", "-f", template, "./..."], text=True)
    return [line.split(maxsplit=2) for line in output.splitlines()]


def replay_weight(directory):
    # Direct YAML fixtures approximate suite runtime without maintaining timing data.
    fixtures = (Path(directory) / "testdata").glob("*")
    count = sum(
        path.is_file() and path.suffix in (".yaml", ".yml") for path in fixtures
    )
    # Client replay tests may have no lifecycle fixtures but still need a shard.
    return max(1, count)


def unit_weight(directory):
    # Compilation dominates unit CI; source size also accounts for generated
    # packages without tests, which must remain in the coverage report.
    return max(1, sum(path.stat().st_size for path in Path(directory).glob("*.go")))


def select_packages(packages, suite, shard, shard_count):
    unit_packages = []
    replay_packages = []
    for import_path, has_tests, directory in packages:
        if REPLAY_PACKAGE.search(import_path) and has_tests == "test":
            replay_packages.append((import_path, directory))
        else:
            # Keep replay helper packages without tests in the normal coverage report.
            unit_packages.append((import_path, directory))

    candidates = unit_packages if suite == "unit" else replay_packages
    weight_for = unit_weight if suite == "unit" else replay_weight
    weighted = [(weight_for(directory), name) for name, directory in candidates]
    groups = [[] for _ in range(shard_count)]
    loads = [0] * shard_count
    # Largest suites go first to avoid concentrating expensive packages in one job.
    # Name and shard-index tie breaks keep independent jobs' assignments identical.
    for weight, name in sorted(weighted, key=lambda item: (-item[0], item[1])):
        target = min(range(shard_count), key=lambda index: loads[index])
        groups[target].append(name)
        loads[target] += weight

    selected = groups[shard - 1]
    print(
        f"{suite.title()} shard {shard}: {len(selected)} packages, weight {loads[shard - 1]}",
        file=sys.stderr,
    )
    return selected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("suite", choices=("unit", "replay"))
    parser.add_argument("--shard", type=int, default=1, help="1-based shard")
    parser.add_argument("--shard-count", type=int, required=True)
    args = parser.parse_args()
    if args.shard_count < 1:
        parser.error("shard count must be positive")
    if not 1 <= args.shard <= args.shard_count:
        parser.error("shard must be between 1 and shard count")

    selected = select_packages(load_packages(), args.suite, args.shard, args.shard_count)
    # Empty arguments would make `go test` run only the repository root package.
    if not selected:
        parser.exit(1, f"No packages selected for {args.suite} shard {args.shard}\n")
    print("\n".join(selected))


if __name__ == "__main__":
    main()
