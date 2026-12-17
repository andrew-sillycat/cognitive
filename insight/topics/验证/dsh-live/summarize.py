"""Check SDK receipts against known results for this credit fixture. Emit no free text."""

import csv
import json
import pathlib
import sys

from run import TASKS

# SHA-256 prefixes of the whole Go preview, including query and anchor.
PATH = "2eed3435942c"
CYCLE = "6de6efc77df8"
EXPECTED = {
    "paths": [PATH],
    "expand": ["19532122842e"],
    "equity": ["6dbc63157b59"],
    "cycles": [CYCLE],
    "chain": [PATH, "6dbc63157b59"],
    "missing": [],
    "limited": [],
    "single": [CYCLE],
    "follow": [],
    "canvas": ["58ada136e9d4"],
    "narrow": [],
    "fresh": [],
}


def summarize(group, row):
    task = row["task"]
    calls = row["calls"]
    events = row["events"]
    if (
        row["stop"] != ["completed"]
        or not row["answer"].strip()
        or events.count("tool/call") != len(calls)
        or events.count("tool/result") != len(calls)
        or any(
            c["code"] != 200
            or not c["sameAsGraphQuery"]
            or c["receipt"]["status"] != "complete"
            for c in calls
        )
    ):
        raise ValueError(f"Missing or incomplete result for {group}/{task}")
    hashes = [c["previewHash"][:12] for c in calls]
    expected = EXPECTED[task]
    if hashes == expected:
        checks = "expected"
    elif hashes[: len(expected)] == expected:
        checks = "extra"
    else:
        checks = "review"
    return [
        group,
        row["model"],
        task,
        row["scope"],
        row["elapsed"],
        events.count("step/start"),
        len(calls),
        ">".join(c["id"] for c in calls),
        ">".join(hashes),
        ">".join(str(len(c["receipt"].get("evidence", []))) for c in calls),
        checks,
    ]


def main():
    if set(TASKS) != set(EXPECTED) or len(sys.argv) < 2:
        raise SystemExit(
            "Provide one or more GROUP=results.jsonl arguments. Check task list."
        )
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(
        [
            "series",
            "model",
            "task",
            "scope",
            "seconds",
            "steps",
            "verified_calls",
            "tools",
            "preview_sha256_prefix",
            "evidence_counts",
            "tool_sequence",
        ]
    )
    for arg in sys.argv[1:]:
        group, filename = arg.split("=", 1)
        with pathlib.Path(filename).open(encoding="utf-8") as reader:
            for line in reader:
                writer.writerow(summarize(group, json.loads(line)))


if __name__ == "__main__":
    main()
