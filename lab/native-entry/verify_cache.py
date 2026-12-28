"""Reproduce the native pixel cache from the exact approved WebP, no source write.
No art generation or image modification. Requires an existing Pillow installation.
"""
import hashlib
from pathlib import Path
import zlib
from PIL import Image

ROOT=Path(__file__).resolve().parent
source=ROOT/"screen.webp"
raw=source.read_bytes()
assert len(raw)==207590
assert hashlib.sha256(raw).hexdigest()=="ae2a59dce78b4d524a49bed4db69c788ec5d44edac749747d037f02c2c15a4ba"
with Image.open(source) as image:
    assert image.size==(1200,1536)
    rgb=image.convert("RGB").tobytes()
assert hashlib.sha256(rgb).hexdigest()=="fd2dadcee3c1aa5ac2be04ea6f2185838c1ca5de43f55fb3ceca9ebdb027aa5c"
existing=(ROOT/"screen.rgb.zlib").read_bytes()
assert hashlib.sha256(existing).hexdigest()=="f9bf4b073f1a90431eb4c9b7d2d816fb1d02fdea00c0b62a79127fc733f8ebbb"
assert zlib.decompress(existing)==rgb
print("Exact source and decoded native pixel cache verified; no file written.")
