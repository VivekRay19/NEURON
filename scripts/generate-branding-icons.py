#!/usr/bin/env python3
"""Generate NEURON desktop branding assets from the official logo source.

The original artwork is preserved byte-for-byte in
assets/branding/neuron-logo-original.png. This script only crops, resizes and
packs that image into the PNG/ICO formats required by Wails and Windows.

Requires Pillow (`pip install pillow`).
"""

from __future__ import annotations

import hashlib
import shutil
import struct
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
BRANDING_DIR = ROOT / "assets" / "branding"
ORIGINAL = BRANDING_DIR / "neuron-logo-original.png"
PNG_OUTPUT = BRANDING_DIR / "neuron-icon.png"
ICO_OUTPUT = BRANDING_DIR / "neuron.ico"
WAILS_APPICON = ROOT / "build" / "appicon.png"
WAILS_WINDOWS_ICON = ROOT / "build" / "windows" / "icon.ico"

# The uploaded 1048x894 source has the logo centred at approximately (543, 443)
# including its full outer glow. This 880x880 crop is centred on that point and
# leaves balanced margins around the complete four-node / X artwork and glow.
CROP_BOX = (103, 3, 983, 883)
CROP_SIZE = 880
PNG_SIZE = 1024
ICO_SIZES = (16, 24, 32, 48, 64, 128, 256)


def sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect_ico(path: Path) -> list[tuple[int, int, int, str]]:
    """Return (width, height, bit_count, payload_format) for each ICO frame."""
    data = path.read_bytes()
    reserved, image_type, count = struct.unpack_from("<HHH", data, 0)
    if reserved != 0 or image_type != 1:
        raise ValueError(f"{path} is not a Windows ICO file")
    frames: list[tuple[int, int, int, str]] = []
    for index in range(count):
        width, height, _colors, _reserved, _planes, bit_count, size, offset = struct.unpack_from(
            "<BBBBHHII", data, 6 + index * 16
        )
        payload = data[offset : offset + size]
        if payload.startswith(b"\x89PNG\r\n\x1a\n"):
            payload_format = "PNG"
        elif payload.startswith(b"\x28\x00\x00\x00"):
            payload_format = "BMP"
        else:
            payload_format = "unknown"
        frames.append((width or 256, height or 256, bit_count, payload_format))
    return frames


def main() -> None:
    if not ORIGINAL.exists():
        raise FileNotFoundError(f"Official logo source not found: {ORIGINAL}")

    with Image.open(ORIGINAL) as source:
        if source.size != (1048, 894):
            raise ValueError(f"Unexpected source dimensions: {source.size}")
        if source.mode != "RGBA" or source.getchannel("A").getextrema() != (255, 255):
            raise ValueError("Expected an opaque RGBA source image")

        cropped = source.convert("RGB").crop(CROP_BOX)
        if cropped.size != (CROP_SIZE, CROP_SIZE):
            raise ValueError(f"Unexpected crop dimensions: {cropped.size}")

        high_resolution = cropped.resize(
            (PNG_SIZE, PNG_SIZE), Image.Resampling.LANCZOS
        ).convert("RGBA")
        high_resolution.save(PNG_OUTPUT, format="PNG", optimize=True)

    # Build each ICO frame explicitly from the 1024px master so every small
    # size receives the same high-quality Lanczos downsampling.
    frames = [
        high_resolution.resize((size, size), Image.Resampling.LANCZOS)
        for size in ICO_SIZES
    ]
    frames[-1].save(
        ICO_OUTPUT,
        format="ICO",
        sizes=[(size, size) for size in ICO_SIZES],
        append_images=frames[:-1],
    )

    # Keep Wails' expected build-time icon inputs in sync with the canonical
    # branding assets. Wails embeds build/windows/icon.ico in the executable
    # and loads it as the window icon.
    WAILS_APPICON.parent.mkdir(parents=True, exist_ok=True)
    WAILS_WINDOWS_ICON.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(PNG_OUTPUT, WAILS_APPICON)
    shutil.copyfile(ICO_OUTPUT, WAILS_WINDOWS_ICON)

    # Verify generated files by reopening them.
    with Image.open(PNG_OUTPUT) as check_png:
        if check_png.size != (PNG_SIZE, PNG_SIZE) or check_png.format != "PNG":
            raise ValueError("Generated PNG failed verification")
    with Image.open(ICO_OUTPUT) as check_ico:
        pillow_sizes = sorted(check_ico.ico.sizes())
    expected_sizes = sorted((size, size) for size in ICO_SIZES)
    if pillow_sizes != expected_sizes:
        raise ValueError(f"ICO verification failed: {pillow_sizes}")
    ico_frames = inspect_ico(ICO_OUTPUT)
    if sorted((w, h) for w, h, _, _ in ico_frames) != expected_sizes:
        raise ValueError(f"ICO header verification failed: {ico_frames}")
    if sha256(PNG_OUTPUT) != sha256(WAILS_APPICON):
        raise ValueError("build/appicon.png is out of sync")
    if sha256(ICO_OUTPUT) != sha256(WAILS_WINDOWS_ICON):
        raise ValueError("build/windows/icon.ico is out of sync")

    print(f"Original: {ORIGINAL} ({sha256(ORIGINAL)})")
    print(f"PNG: {PNG_OUTPUT} ({PNG_SIZE}x{PNG_SIZE}, {PNG_OUTPUT.stat().st_size} bytes)")
    print(f"ICO: {ICO_OUTPUT} ({len(ico_frames)} frames, {ICO_OUTPUT.stat().st_size} bytes)")
    for width, height, bit_count, payload_format in sorted(ico_frames):
        print(f"  {width}x{height} {bit_count}-bit {payload_format}")
    print(f"Synced: {WAILS_APPICON}")
    print(f"Synced: {WAILS_WINDOWS_ICON}")


if __name__ == "__main__":
    main()
