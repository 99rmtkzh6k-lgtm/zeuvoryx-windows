"""LAB-only paired native scanner gate with real, hash-verified local AI CPU load."""
from pathlib import Path
from threading import Thread, Event
from urllib.request import Request, build_opener, ProxyHandler
import json, os, socket, subprocess, time, uuid

directory = Path(os.environ["RUNNER_TEMP"]) / "zvx-local-ai-smoke"
model = directory / "Qwen3-0.6B-Q8_0.gguf"
engines = list((directory / "engine").rglob("llama-server.exe"))
assert len(engines) == 1 and model.is_file()
test_bin = directory / "scanner-gate.exe"
run = ["go", "test", "-c", "-tags", "build48gate", "-o", str(test_bin), "."]
subprocess.run(run, check=True, timeout=240)
gate = [str(test_bin), "-test.v", "-test.timeout=5m", "-test.run", "^TestBuild48(QuickControlled|CancelActual|QuarantineRoundTrip)$"]
def scanner():
    start = time.monotonic()
    subprocess.run(gate, check=True, timeout=300)
    return start, time.monotonic()
b0, b1 = scanner()
print(f"PAIRED baseline scanner gate elapsed_ms={(b1-b0)*1000:.0f}", flush=True)
with socket.socket() as s:
    s.bind(("127.0.0.1", 0))
    port = s.getsockname()[1]
key = uuid.uuid4().hex
base = f"http://127.0.0.1:{port}"
opener = build_opener(ProxyHandler({}))
def request(path, body=None, timeout=10):
    headers = {"Authorization":f"Bearer {key}"}
    data = None
    if body is not None:
        headers["Content-Type"]="application/json"
        data = json.dumps(body).encode()
    with opener.open(Request(base+path, data=data, headers=headers), timeout=timeout) as r:
        return json.load(r)
args = [str(engines[0]), "-m", str(model), "--host", "127.0.0.1", "--port", str(port), "-c", "1024", "-t", "2", "-tb", "2", "-np", "1", "-ngl", "0", "--no-webui", "--reasoning-budget", "0"]
with (directory / "llama-server-coexist.log").open("wb") as logfile:
    proc = subprocess.Popen(args, cwd=engines[0].parent, env={**os.environ, "LLAMA_API_KEY":key}, stdout=logfile, stderr=logfile, creationflags=subprocess.BELOW_NORMAL_PRIORITY_CLASS | subprocess.CREATE_NO_WINDOW)
    stop = Event()
    issued = Event()
    results = []
    errors = []
    worker = None
    try:
        for i in range(90):
            if proc.poll() is not None:
                raise RuntimeError(f"AI exited: {proc.returncode}")
            try:
                if request("/health", timeout=2)["status"] == "ok":
                    break
            except Exception:
                pass
            time.sleep(.5)
        else:
            raise RuntimeError("AI engine startup timeout")
        model_id = request("/v1/models")["data"][0]["id"]
        def infer():
            while not stop.is_set():
                start = time.monotonic()
                issued.set()
                try:
                    r = request("/v1/chat/completions", {
                        "model":model_id, "messages":[{"role":"system","content":"Responda em português. Você é um assistente de navegação; não execute comandos."},{"role":"user","content":"O aplicativo chama-se ZEUVORYX. Diga o nome do aplicativo e explique em cinco frases que o usuário escolhe a varredura e pode consultar ajuda. /no_think"}],"temperature":0,"max_tokens":128,"stream":False}, timeout=90)
                    end = time.monotonic()
                    content = r["choices"][0]["message"]["content"] or ""
                    if not content.strip() or "ZEUVORYX" not in content.upper():
                        raise RuntimeError("Controlled response failed")
                    results.append((start,end,r.get("usage",{}).get("completion_tokens")))
                except Exception as e:
                    errors.append(str(e))
                    stop.set()
        worker = Thread(target=infer, daemon=True)
        worker.start()
        assert issued.wait(5), "AI request not started"
        c0,c1 = scanner()
        stop.set()
        worker.join(95)
        if worker.is_alive() or errors:
            raise RuntimeError(f"Inference worker failed: {errors}")
        overlapping = [(a,b,n) for a,b,n in results if a<c1 and b>c0]
        if not overlapping:
            raise RuntimeError("No actual inference request overlapped scanner gate")
        print(f"PAIRED concurrent scanner gate elapsed_ms={(c1-c0)*1000:.0f}; request_overlap={len(overlapping)}; successful_requests={len(results)}; baseline_ms={(b1-b0)*1000:.0f}",flush=True)
        print("PASS: native controlled scan/cancel/quarantine with local AI requests overlapping (not physical PC, not WebView2/ClamAV).",flush=True)
    finally:
        stop.set()
        if proc.poll() is None:
            proc.kill()
            proc.wait(timeout=10)
