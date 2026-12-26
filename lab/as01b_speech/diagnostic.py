"""Isolated LAB speech diagnosis. No product or microphone claims."""
import audioop
import base64
import csv
import hashlib
import io
import json
import pathlib
import subprocess
import sys
import tarfile
import unicodedata
import urllib.request
import wave

REV = "70bb2e84b976b7e960aa89f1c648e09c59f894dd"
BASE = "https://huggingface.co/datasets/google/fleurs/resolve/" + REV + "/data/"
WORKER_SHA = "1305178e4df8bded748c000884f220241f6426c593d0fdacdae0fae07acfd94a"
LANGS = {"pt": "pt_br", "en": "en_us"}
COUNT = 6
MAX_SAMPLES = 91200  # 5.7s + 0.3s silence = existing 6s worker cap.

def norm(s):
    s = unicodedata.normalize("NFKD", s.casefold())
    return " ".join("".join(c if c.isalnum() else "" if unicodedata.combining(c) else " " for c in s).split())

def fetch(url, dest, cap):
    sha = hashlib.sha256()
    total = 0
    with urllib.request.urlopen(url, timeout=90) as response, dest.open("xb") as out:
        if not response.geturl().startswith("https://"):
            raise ValueError("insecure redirect")
        while chunk := response.read(1024*1024):
            total += len(chunk)
            if total > cap:
                raise ValueError("source exceeded byte limit")
            sha.update(chunk)
            out.write(chunk)
    if not total:
        raise ValueError("empty source")
    return {"url": url, "bytes": total, "observed_sha256": sha.hexdigest()}

def rows(tsv):
    result = {}
    for row in csv.reader(io.StringIO(tsv), delimiter="\t", quoting=csv.QUOTE_NONE):
        if len(row) != 7 or not row[1].endswith(".wav"):
            raise ValueError("unexpected FLEURS TSV format")
        ref = norm(row[3])
        if row[1] in result:
            raise ValueError("duplicate recording id")
        result[row[1]] = (ref, int(row[5]))
    return result

def pcm(blob):
    with wave.open(io.BytesIO(blob), "rb") as w:
        n, rate, width, ch = w.getnframes(), w.getframerate(), w.getsampwidth(), w.getnchannels()
        if not 0 < rate <= 96000 or not 0 < n or width not in (2, 3, 4) or ch not in (1, 2):
            raise ValueError("unsupported recording")
        if n * 16000 > MAX_SAMPLES * rate:
            return None
        data = w.readframes(n)
        if len(data) != n * width * ch:
            raise ValueError("truncated recording")
        if width != 2:
            data = audioop.lin2lin(data, width, 2)
        if ch == 2:
            data = audioop.tomono(data, 2, .5, .5)
        if rate != 16000:
            data, _ = audioop.ratecv(data, 2, 1, rate, 16000, None)
        if len(data) > MAX_SAMPLES*2:
            return None
        return data + b"\0" * 9600

def select(tsv, archive):
    refs = rows(tsv)
    eligible = {name for name, (ref, n) in refs.items() if 3 <= len(ref.split()) <= 12 and 0 < n <= MAX_SAMPLES}
    found = {}
    with tarfile.open(archive, "r|gz") as tar:
        for member in tar:
            name = pathlib.PurePosixPath(member.name).name
            if name not in eligible:
                continue
            if name in found or not member.isfile() or not 0 < member.size <= 4*1024*1024:
                raise ValueError("invalid or duplicate archive member")
            data = pcm(tar.extractfile(member).read())
            if data is not None:
                found[name] = data
    # Fixed deterministic selection without any recognition outcomes.
    seen, selected = set(), []
    for name in sorted(found, key=lambda x: (refs[x][1], x)):
        ref = refs[name][0]
        if ref in seen:
            continue
        seen.add(ref)
        selected.append((name, ref, found[name]))
        if len(selected) == COUNT:
            break
    if len(selected) != COUNT:
        raise ValueError(f"only {len(selected)} eligible complete recordings")
    return selected

def acquire(out):
    out.mkdir()
    report = {"source": "Google Research / FLEURS contributors", "revision": REV, "license": "CC BY 4.0 https://creativecommons.org/licenses/by/4.0/", "modifications": "deterministic selection, PCM16 mono 16kHz conversion, 0.3s silence padding; no transcript truncation", "languages": {}}
    for lang, subset in LANGS.items():
        tsv, archive = out / (lang+".tsv"), out / (lang+".tar.gz")
        sources = [fetch(BASE+subset+"/test.tsv", tsv, 4*1024*1024), fetch(BASE+subset+"/audio/test.tar.gz", archive, 450*1024*1024)]
        selected = select(tsv.read_text(encoding="utf-8"), archive)
        clips = []
        for i, (name, ref, data) in enumerate(selected):
            file = f"{lang}-{i}.pcm"
            (out/file).write_bytes(data)
            clips.append({"file": file, "recording": name, "reference": ref, "sha256": hashlib.sha256(data).hexdigest(), "bytes": len(data)})
        report["languages"][lang] = {"sources": sources, "clips": clips}
        tsv.unlink()
        archive.unlink()
    (out/"manifest.json").write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")

def run_worker(root, lang, data):
    request = json.dumps({"language": lang, "mode": "pcm", "consent": True, "pcm": base64.b64encode(data).decode("ascii")}).encode()
    if len(request) > 300000:
        raise ValueError("worker input cap")
    result = subprocess.run([str(root/"ZeusSTT.exe"), str(root)], input=request, capture_output=True, check=True, timeout=35)
    if len(result.stdout) > 16384:
        raise ValueError("worker output cap")
    reply = json.loads(result.stdout)
    if reply.get("status") not in ("ready", "silence"):
        raise ValueError(f"unexpected worker status: {reply}")
    return reply

def diagnose(root, fixtures, report_path):
    if hashlib.sha256((root/"ZeusSTT.exe").read_bytes()).hexdigest() != WORKER_SHA:
        raise ValueError("worker pin mismatch")
    manifest = json.loads((fixtures/"manifest.json").read_text(encoding="utf-8"))
    if manifest["revision"] != REV or set(manifest["languages"]) != set(LANGS):
        raise ValueError("fixture manifest mismatch")
    report = {"scope": "isolated verified native worker; no installation or physical microphone proof", "release_authorized": False, "worker_sha256": WORKER_SHA, "languages": {}}
    def save():
        report_path.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    save()
    for lang in LANGS:
        clips = manifest["languages"][lang]["clips"]
        if len(clips) != COUNT or len({c["reference"] for c in clips}) != COUNT:
            raise ValueError("selection contract mismatch")
        silence = run_worker(root, lang, b"\0"*64000)
        results = []
        report["languages"][lang] = {"silence": silence, "results": results}
        save()
        for i, c in enumerate(clips):
            if c["file"] != f"{lang}-{i}.pcm":
                raise ValueError("fixture path mismatch")
            data = (fixtures/c["file"]).read_bytes()
            if len(data) != c["bytes"] or len(data) > 192000 or hashlib.sha256(data).hexdigest() != c["sha256"]:
                raise ValueError("fixture digest/size mismatch")
            reply = run_worker(root, lang, data)
            result = {**c, "reply": reply, "exact": reply["status"] == "ready" and norm(reply.get("text", "")) == c["reference"]}
            results.append(result)
            print(json.dumps(result, ensure_ascii=True), flush=True)
            save()
    ok = all(v["silence"] == {"status": "silence"} and any(c["exact"] for c in v["results"]) for v in report["languages"].values())
    report["diagnostic_positive"] = ok
    save()
    if not ok:
        raise SystemExit("Natural speech diagnostic failed; do not advance or weaken acceptance.")

if __name__ == "__main__":
    if sys.argv[1] == "acquire":
        acquire(pathlib.Path(sys.argv[2]))
    elif sys.argv[1] == "diagnose":
        diagnose(*(pathlib.Path(p).resolve() for p in sys.argv[2:]))
    else:
        raise SystemExit("unknown mode")
