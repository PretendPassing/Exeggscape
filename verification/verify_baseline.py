#!/usr/bin/env python3
"""Record or verify the read-only source reference used for the clean rewrite.

Usage:
    python3 verification/verify_baseline.py --record /path/to/original/source
    python3 verification/verify_baseline.py /path/to/original/source

The manifest contains data hashes, never code from the reference application.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path


def snapshot(root: Path) -> dict[str, str]:
    return {
        str(path.relative_to(root)).replace("\\", "/"): hashlib.sha256(path.read_bytes()).hexdigest()
        for path in sorted(root.rglob("*"))
        if path.is_file() and ".git" not in path.relative_to(root).parts
    }


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--record", action="store_true", help="Create initial reference manifest")
    parser.add_argument("reference_root", type=Path)
    args = parser.parse_args()
    root = args.reference_root.resolve(strict=True)
    manifest_path = Path(__file__).with_name("reference_source_sha256.json")
    actual = snapshot(root)
    if args.record:
        if manifest_path.exists():
            parser.error("Reference manifest already exists; refusing to replace the baseline")
        manifest_path.write_text(json.dumps({"algorithm": "sha256", "files": actual}, indent=2) + "\n")
        print(f"Recorded reference: {len(actual)} files")
        return
    expected = json.loads(manifest_path.read_text())["files"]
    changed = sorted(path for path in expected.keys() & actual.keys() if expected[path] != actual[path])
    missing = sorted(expected.keys() - actual.keys())
    added = sorted(actual.keys() - expected.keys())
    if changed or missing or added:
        raise SystemExit(json.dumps({"changed": changed, "missing": missing, "added": added}, indent=2))
    print(f"PASS: original reference unchanged ({len(actual)} files)")


if __name__ == "__main__":
    main()
