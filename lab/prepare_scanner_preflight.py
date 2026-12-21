"""Preflight only: recover scanner fixes while excluding Arcade and parental UI/bindings.

No installation or release is authorized by this script.
"""
import sys
from pathlib import Path
from prepare_build48 import patch_html

ROOT = Path(__file__).resolve().parent.parent
FORBIDDEN = (
    "zGamesNav314", "zFamilyNav314", "zGameCatalog", "zFamily314",
    "zArcade2048", "zRetroCatalog", "allowLocalGame315",
    "familyStatus314", "familySave314", "familyRate314", "familyDNSCheck314",
)
REQUIRED = (
    'id="start"', 'id="quick"', 'id="stop"', 'id="reports315"',
    'id="zLabNotice"', 'id="zLiveCoverage"', 'id="z310Speed"',
    "z48CancelAt", "inventory_314?.scanner_done", "Microsoft Defender",
)

def check_scope(html, native, generated_games=False):
    for token in FORBIDDEN:
        if token in html or token in native:
            raise RuntimeError("Excluded Arcade/parental binding found: " + token)
    if generated_games:
        raise RuntimeError("Unexpected generated Arcade native file")
    for token in REQUIRED:
        if token not in html:
            raise RuntimeError("Required scanner/UI marker missing: " + token)

def main():
    html_path = ROOT / "desktop.html"
    native_path = ROOT / "desktop_windows.go"
    html = html_path.read_text(encoding="utf-8")
    native = native_path.read_text(encoding="utf-8")
    if sys.argv[1:] == []:
        html = patch_html(html, include_games=False)
        check_scope(html, native, (ROOT / "games314_windows.go").exists())
        html_path.write_text(html, encoding="utf-8")
    elif sys.argv[1:] == ["--check"]:
        check_scope(html, native, (ROOT / "games314_windows.go").exists())
    else:
        raise SystemExit("Usage: prepare_scanner_preflight.py [--check]")
    print("Scanner-only preflight: scope and shared scan UI markers verified.")

if __name__ == "__main__":
    main()
