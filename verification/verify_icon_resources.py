#!/usr/bin/env python3
"""Read-only audit of the preserved badge, ICO and COFF/PE icon resource tree."""
from __future__ import annotations

import argparse
import hashlib
import json
import struct
from pathlib import Path


def icon_frames(data: bytes) -> list[tuple[int, int, bytes]]:
    assert struct.unpack_from("<HH", data) == (0, 1), "not an ICO"
    count = struct.unpack_from("<H", data, 4)[0]
    out = []
    for i in range(count):
        w, h, _, _, planes, depth, size, offset = struct.unpack_from("<BBBBHHII", data, 6 + 16 * i)
        assert planes == 1 and depth == 32 and offset + size <= len(data)
        out.append((w or 256, h or 256, data[offset:offset + size]))
    return out


def resources(data: bytes) -> dict[tuple[int, ...], bytes]:
    pe = data[:2] == b"MZ"
    header = struct.unpack_from("<I", data, 0x3C)[0] + 4 if pe else 0
    if pe:
        assert data[header - 4:header] == b"PE\0\0"
    _, count, _, _, _, optional_size, _ = struct.unpack_from("<HHIIIHH", data, header)
    section_start = header + 20 + optional_size
    sections = []
    for i in range(count):
        offset = section_start + 40 * i
        name = data[offset:offset + 8].rstrip(b"\0")
        virtual_size, rva, raw_size, raw_offset = struct.unpack_from("<IIII", data, offset + 8)
        sections.append((name, rva, max(virtual_size, raw_size), raw_offset))

    def address(rva: int) -> int:
        for _, start, size, offset in sections:
            if start <= rva < start + size:
                return offset + rva - start
        raise AssertionError(f"unmapped resource RVA {rva:x}")

    if pe:
        optional = header + 20
        magic = struct.unpack_from("<H", data, optional)[0]
        directory = optional + (112 if magic == 0x20B else 96)
        resource_rva, _ = struct.unpack_from("<II", data, directory + 16)
        base = address(resource_rva)
    else:
        base = next(offset for name, _, _, offset in sections if name == b".rsrc")

    found = {}

    def visit(relative: int, path: tuple[int, ...]) -> None:
        named, ordinal = struct.unpack_from("<HH", data, base + relative + 12)
        for i in range(named + ordinal):
            key, offset = struct.unpack_from("<II", data, base + relative + 16 + 8 * i)
            assert key & 0x80000000 == 0, "unexpected named icon resource"
            if offset & 0x80000000:
                visit(offset & 0x7FFFFFFF, path + (key,))
            else:
                rva, size, _, _ = struct.unpack_from("<IIII", data, base + offset)
                start = address(rva) if pe else base + rva
                blob = data[start:start + size]
                assert len(blob) == size
                found[path + (key,)] = blob

    visit(0, ())
    return found


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--exe", type=Path, help="also inspect a linked Windows executable")
    parser.add_argument("--out", type=Path)
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    badge = (root / "internal/ui/assets/badge.png").read_bytes()
    assert hashlib.sha256(badge).hexdigest() == "ab34ba38d18b037db991ec54f7f97e0906d88d294028c83657dc9e8498080697"
    ico = (root / "internal/ui/assets/exeggscape.ico").read_bytes()
    frames = icon_frames(ico)
    assert len(frames) == 9 and any(blob == badge for _, _, blob in frames)
    targets = [root / "cmd/exeggscape/rsrc_windows_amd64.syso"]
    if args.exe:
        targets.append(args.exe.resolve())
    audits = []
    for path in targets:
        tree = resources(path.read_bytes())
        groups = [(keys, blob) for keys, blob in tree.items() if keys[0] == 14]
        assert len(groups) == 1 and groups[0][0][1] == 1
        keys, group = groups[0]
        assert struct.unpack_from("<HHH", group) == (0, 1, len(frames))
        for i, (width, height, blob) in enumerate(frames):
            w, h, _, _, planes, depth, size, icon_id = struct.unpack_from("<BBBBHHIH", group, 6 + 14 * i)
            assert (w or 256, h or 256, planes, depth, size) == (width, height, 1, 32, len(blob))
            assert tree[(3, icon_id, keys[2])] == blob
        audits.append({"file": path.name, "group_id": keys[1], "language": keys[2], "frames": len(frames), "all_icon_payloads_match_ico": True})
    report = {"badge_preserved": True, "ico_frames": [[w, h] for w, h, _ in frames], "resources": audits,
              "native_visual_test_performed": False}
    text = json.dumps(report, indent=2) + "\n"
    if args.out:
        args.out.write_text(text)
    print(text, end="")


if __name__ == "__main__":
    main()
