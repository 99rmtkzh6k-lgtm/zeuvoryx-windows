"""Isolated LAB staging of the already verified Complete candidate."""
import pathlib
import struct
import sys

from verify_complete_model_candidate import CANDIDATE
from verify_zeus_runtime import download_verified

def main():
    root = pathlib.Path(sys.argv[1]).resolve(strict=True)
    if not root.is_dir() or not (root / "bin" / "llama-server.exe").is_file() or not (root / "model.gguf").is_file():
        raise ValueError("expected existing Balanced runtime staging")
    path = root / "model-complete.gguf"
    if path.exists():
        raise ValueError("Complete path already occupied")
    c = CANDIDATE
    if c["model"] != "Qwen2.5-1.5B-Instruct-Q4_K_M" or c["sha256"] != "6a1a2eb6d15622bf3c96857206351ba97e1af16c30d7a74ee38970e434e9407e" or c["bytes"] != 1117320736:
        raise ValueError("candidate identity differs")
    proof = download_verified(c, path, c["bytes"])
    if proof["bytes"] != c["bytes"] or path.stat().st_size != c["bytes"]:
        raise ValueError("Complete length differs")
    with path.open("rb") as stream:
        magic, version, tensors, metadata = struct.unpack("<4sIQQ", stream.read(24))
    if (magic, version, tensors, metadata) != (b"GGUF", 3, 339, 26):
        raise ValueError("Complete GGUF metadata differs from accepted evidence")
    print("Complete staged with verified SHA256 and GGUF header", flush=True)

if __name__ == "__main__":
    main()
