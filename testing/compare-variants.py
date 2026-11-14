#!/usr/bin/env python3
"""Compares the harness reports of two data-plane variants (GraalVM native and JVM).

    compare-variants.py <native dir> <jvm dir>

Every `results/*.json` report is matched with the other variant's by its path relative to
the variant's directory and its test name; the key metrics of every configuration are
printed as a Markdown table: the mean in each variant and their ratio (JVM / native).
"""

import json
import re
import sys
from pathlib import Path

KEY = re.compile(
    r"^(deploy_s|convergence_s|dt_convergence_s|ws_ready_max_s"
    r"|throughput_msg_s|latency_ms_(p50|p99)"
    r"|[a-z_]+_total_mib_mean|digitaltwin_per_container_mib_mean"
    r"|cpu_test_sut_s|cpu_test_digitaltwin_s|node_cpu_util_max)$"
)


def reports(root: Path) -> dict:
    """The latest report of every test, by (folder relative to root, test)."""
    out = {}
    for path in sorted(root.rglob("results/*.json")):
        try:
            report = json.loads(path.read_text())
        except (OSError, json.JSONDecodeError) as e:
            print(f"warning: skipping {path}: {e}", file=sys.stderr)
            continue
        folder = path.parent.parent.relative_to(root)
        out[(str(folder), report["test"])] = report
    return out


def fmt(x) -> str:
    return "–" if x is None else f"{x:.3g}"


def main() -> int:
    if len(sys.argv) != 3:
        print(__doc__, file=sys.stderr)
        return 2
    native, jvm = (reports(Path(d)) for d in sys.argv[1:])
    print("| test | config | metric | native | jvm | jvm / native |")
    print("|---|---|---|---:|---:|---:|")
    for key in sorted(native.keys() | jvm.keys()):
        n, j = native.get(key), jvm.get(key)
        name = f"{key[0]}: {key[1]}"
        if n is None or j is None:
            print(f"| {name} | | missing in {'native' if n is None else 'jvm'} | | | |")
            continue
        for param in ("saturating_dts", "max_unsaturated_dts"):
            a, b = n["parameters"].get(param), j["parameters"].get(param)
            if a is not None or b is not None:
                ratio = fmt(b / a) if a and b is not None else "–"
                print(f"| {name} | | {param} | {fmt(a)} | {fmt(b)} | {ratio} |")
        configs = {c["label"]: c for c in j["configs"]}
        for c in n["configs"]:
            other = configs.get(c["label"])
            if other is None:
                continue
            for metric in c.get("metric_order", c["summary"]):
                if not KEY.match(metric) or metric not in other["summary"]:
                    continue
                a = c["summary"][metric]["mean"]
                b = other["summary"][metric]["mean"]
                ratio = fmt(b / a) if a and b is not None else "–"
                print(f"| {name} | {c['label']} | {metric} | {fmt(a)} | {fmt(b)} | {ratio} |")
    return 0


if __name__ == "__main__":
    sys.exit(main())
