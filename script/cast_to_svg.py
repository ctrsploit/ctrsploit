#!/usr/bin/env python3
"""Render a reviewed asciicast v2 recording with the local svg-term CLI."""

import argparse
import json
import math
import shutil
import subprocess
import tempfile
import xml.etree.ElementTree as ET
from pathlib import Path


def output_stream(source):
    """Keep only terminal dimensions and output events, excluding recorded input."""
    with source.open(encoding="utf-8") as stream:
        header = json.loads(stream.readline())
        if not isinstance(header, dict) or header.get("version") != 2:
            raise ValueError("expected an asciicast v2 recording")
        clean = {"version": 2}
        for key in ("width", "height"):
            value = header.get(key)
            if type(value) is not int or value <= 0:
                raise ValueError(f"invalid terminal {key}")
            clean[key] = value

        lines = [json.dumps(clean)]
        for number, line in enumerate(stream, 2):
            try:
                event = json.loads(line)
            except json.JSONDecodeError as error:
                raise ValueError(f"invalid JSON on line {number}") from error
            if not (
                isinstance(event, list)
                and len(event) == 3
                and type(event[0]) in (int, float)
                and math.isfinite(event[0])
                and event[0] >= 0
                and isinstance(event[1], str)
                and isinstance(event[2], str)
            ):
                raise ValueError(f"invalid event on line {number}")
            if event[1] == "o":
                lines.append(json.dumps(event))
    if len(lines) == 1:
        raise ValueError("recording contains no output events")
    return ("\n".join(lines) + "\n").encode()


def convert(source, destination):
    if destination.exists() and source.samefile(destination):
        raise ValueError("input and output must be different files")
    renderer = shutil.which("svg-term")
    if not renderer:
        raise FileNotFoundError("install svg-term-cli and put svg-term on PATH")
    data = output_stream(source)
    result = subprocess.run([renderer], input=data, stdout=subprocess.PIPE, check=True)
    if ET.fromstring(result.stdout).tag not in ("svg", "{http://www.w3.org/2000/svg}svg"):
        raise ValueError("svg-term did not return an SVG document")

    # Replace the destination only after rendering and writing have succeeded.
    with tempfile.TemporaryDirectory(dir=destination.parent) as directory:
        staged = Path(directory) / "video.svg"
        staged.write_bytes(result.stdout)
        staged.replace(destination)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("recording", type=Path)
    parser.add_argument("svg", type=Path)
    args = parser.parse_args()
    try:
        convert(args.recording, args.svg)
    except (ValueError, OverflowError, OSError, ET.ParseError,
            subprocess.CalledProcessError) as error:
        parser.exit(1, f"{parser.prog}: {error}\n")


if __name__ == "__main__":
    main()
