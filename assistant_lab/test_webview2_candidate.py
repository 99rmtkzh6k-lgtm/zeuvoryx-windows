"""Audit the built Windows candidate's actual WebView2 DOM through loopback CDP.
No product debug option, registry edit, external media, scanner action or Qwen.
"""
import ctypes
import json
import os
from pathlib import Path
from ctypes import wintypes
import socket
import subprocess
import tempfile
import time
import urllib.request

from playwright.sync_api import sync_playwright, expect

ROOT = Path(__file__).resolve().parent.parent
DIST = ROOT / "dist"
EVIDENCE = ROOT / "native-webview2-evidence"
EVIDENCE.mkdir(exist_ok=True)

def wait_cdp(proc, port):
    url = f"http://127.0.0.1:{port}"
    started = time.monotonic()
    attempts = []
    deadline = started + 45
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            raise AssertionError(f"Native process exited: {proc.returncode}")
        try:
            with urllib.request.urlopen(url + "/json/version", timeout=1) as response:
                info = json.load(response)
                attempts.append({"elapsed": time.monotonic()-started, "http_status": response.status, "browser": info.get("Browser"), "websocket_present": bool(info.get("webSocketDebuggerUrl"))})
                if info.get("webSocketDebuggerUrl"):
                    print("CDP_ATTEMPTS", json.dumps(attempts), flush=True)
                    return url, info.get("Browser", "unknown")
        except (OSError, ValueError) as exc:
            attempts.append({"elapsed": time.monotonic()-started, "error": type(exc).__name__, "errno": getattr(exc, "errno", None)})
        time.sleep(0.5)
    print("CDP_ATTEMPTS", json.dumps(attempts), flush=True)
    raise AssertionError("Actual WebView2 loopback debugging endpoint not observed")


def collect_native_diagnostics(proc, port, profile, mode):
    """Best-effort failure evidence; never replace the original assertion."""
    try:
        script = r"""
$ErrorActionPreference = 'Stop'
$root = [int]$env:ZVX_DIAG_PID
$port = [int]$env:ZVX_DIAG_PORT
$all = @(Get-CimInstance Win32_Process)
$ids = @($root)
do {
    $old = $ids.Count
    $ids = @($ids + @($all | Where-Object { $_.ParentProcessId -in $ids } | ForEach-Object ProcessId) | Sort-Object -Unique)
} while ($ids.Count -gt $old)
$processes = @($all | Where-Object { $_.ProcessId -in $ids } | ForEach-Object {
    $flags = @([regex]::Matches([string]$_.CommandLine, '--remote-debugging-(?:port|address)=[^\s"]+') | ForEach-Object Value)
    [pscustomobject]@{pid=$_.ProcessId; parent=$_.ParentProcessId; name=$_.Name; executable=$_.ExecutablePath; debugging_flags=$flags}
})
$listeners = @(Get-NetTCPConnection -State Listen -ErrorAction SilentlyContinue | Where-Object { $_.LocalPort -eq $port -or $_.OwningProcess -in $ids } | Select-Object LocalAddress,LocalPort,OwningProcess)
[pscustomobject]@{processes=$processes; listeners=$listeners; collector_elevated=([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)} | ConvertTo-Json -Depth 6
"""
        env = os.environ.copy()
        env.update(ZVX_DIAG_PID=str(proc.pid), ZVX_DIAG_PORT=str(port))
        result = subprocess.run(["powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script],
                                env=env, capture_output=True, text=True, timeout=20)
        evidence = {"pid": proc.pid, "requested_port": port, "profile": str(profile),
                    "exit_code": proc.poll(), "collector_exit": result.returncode,
                    "active_port_files": [str(p.relative_to(profile)) for p in Path(profile).rglob("DevToolsActivePort")]}
        if result.returncode == 0:
            evidence["windows"] = json.loads(result.stdout)
        else:
            evidence["collector_error"] = result.stderr[-2000:]
        print("NATIVE_DIAGNOSTICS", json.dumps(evidence, ensure_ascii=True), flush=True)
        (EVIDENCE / (mode + "-diagnostics.json")).write_text(json.dumps(evidence, indent=2), encoding="utf-8")
    except Exception as exc:
        print("NATIVE_DIAGNOSTIC_ERROR", type(exc).__name__, flush=True)

def close_process(proc):
    if proc.poll() is not None:
        return
    # Ask only the process we started to close normally. No other user process.
    user32 = ctypes.windll.user32
    user32.GetWindowThreadProcessId.argtypes=[wintypes.HWND,ctypes.POINTER(wintypes.DWORD)]
    user32.IsWindowVisible.argtypes=[wintypes.HWND]
    user32.PostMessageW.argtypes=[wintypes.HWND,wintypes.UINT,wintypes.WPARAM,wintypes.LPARAM]
    callback_type = ctypes.WINFUNCTYPE(wintypes.BOOL,wintypes.HWND,wintypes.LPARAM)
    user32.EnumWindows.argtypes=[callback_type,wintypes.LPARAM]
    def close_window(hwnd, _):
        pid = wintypes.DWORD()
        user32.GetWindowThreadProcessId(hwnd, ctypes.byref(pid))
        if pid.value == proc.pid and user32.IsWindowVisible(hwnd):
            user32.PostMessageW(hwnd, 0x0010, 0, 0)
        return True
    user32.EnumWindows(callback_type(close_window), 0)
    try:
        proc.wait(timeout=10)
    except subprocess.TimeoutExpired:
        proc.terminate()
        proc.wait(timeout=10)
        raise AssertionError("Native process did not close normally")

def find_page(browser, selector):
    deadline = time.monotonic() + 25
    while time.monotonic() < deadline:
        for context in browser.contexts:
            for page in context.pages:
                if page.locator(selector).count() == 1:
                    return page
        time.sleep(0.25)
    raise AssertionError(f"Actual native page not found: {selector}")

def desktop(page):
    page.wait_for_function("document.readyState==='complete' && typeof window.zvxGuideRequest==='function'")
    modal = page.locator("#zvxFirstOpening")
    if modal.count() and modal.is_visible():
        modal.get_by_role("button",name="ENTENDI, PODE ABRIR").click()
    errors = []
    page.on("pageerror",lambda e: errors.append(str(e)))
    page.evaluate("""() => {
      window.zvxNativeAuditClicks=0;
      document.addEventListener('click',()=>window.zvxNativeAuditClicks++,true);
    }""")
    detail = page.locator("#zGuideDetails")
    message = page.locator("#zGuideMessage")
    registry = json.loads((ROOT/"assistant_lab/zeus_registry.json").read_text(encoding="utf-8"))
    assert page.evaluate("window.zvxGuideRegistry") == registry
    language = page.evaluate("(document.documentElement.lang||'pt').toLowerCase().split('-')[0]")
    language = language if language in ("pt","en","es") else "pt"
    labels = {"pt":"Descrição cadastrada","en":"Registered description","es":"Descripción registrada"}
    records = {c["id"]:c for c in registry["controls"]}
    for cycle in (1,2):
        for key, query in (("full","varredura completa"),("quick","varredura rápida")):
            c = records[key]
            target = page.locator(c["selector"])
            expect(target).to_have_count(1)
            expect(target).to_be_visible()
            expect(target).to_be_enabled(timeout=20000)
            page.evaluate("(query)=>window.zvxGuideRequest(query)",query)
            expect(page.locator(".zGuideTarget")).to_have_count(1)
            expect(detail).to_have_text(labels[language]+": "+c["description"][language])
            expect(detail).to_have_attribute("data-registry-status",c["status"])
            expect(message).to_be_visible()
            snapshot = target.evaluate("""n => {
              const s=getComputedStyle(n),r=n.getBoundingClientRect();
              return {ready:document.readyState,guideReady:typeof window.zvxGuideRequest==='function',
                visible:n.getClientRects().length>0&&s.visibility==='visible',
                enabled:!n.disabled&&n.getAttribute('aria-disabled')!=='true',
                classes:n.className,count:document.querySelectorAll('.zGuideTarget').length,
                message:document.querySelector('#zGuideMessage').innerText,
                detail:document.querySelector('#zGuideDetails').innerText,
                clicks:window.zvxNativeAuditClicks,viewport:[innerWidth,innerHeight],
                rect:r.toJSON(),outline:{style:s.outlineStyle,width:parseFloat(s.outlineWidth),color:s.outlineColor}};
            }""")
            print("NATIVE_GUIDE",cycle,key,json.dumps(snapshot,ensure_ascii=True),flush=True)
            assert snapshot["ready"]=="complete" and snapshot["guideReady"]
            assert snapshot["visible"] and snapshot["enabled"] and snapshot["count"]==1
            assert "zGuideTarget" in snapshot["classes"].split() and snapshot["clicks"]==0
            o,r,v = snapshot["outline"],snapshot["rect"],snapshot["viewport"]
            assert o["style"]=="solid" and o["width"]>=3 and o["color"].replace(" ","")=="rgb(35,183,123)"
            assert r["width"]>0 and r["height"]>0
            assert r["left"]>=-1 and r["top"]>=-1 and r["right"]<=v[0]+1 and r["bottom"]<=v[1]+1, snapshot
            if language=="pt":
                x=(r["left"]+r["right"])/(2*v[0]);y=(r["top"]+r["bottom"])/(2*v[1])
                h="lado esquerdo" if x<1/3 else "lado direito" if x>2/3 else "no centro"
                vtext="em cima" if y<1/3 else "embaixo" if y>2/3 else "na altura do meio"
                assert h+", "+vtext in snapshot["message"], snapshot
    page.evaluate("window.zvxGuideRequest('<script>window.evil=true</script>')")
    expect(page.locator(".zGuideTarget")).to_have_count(0)
    assert page.evaluate("typeof window.evil")=="undefined"
    assert page.evaluate("window.zvxNativeAuditClicks")==0
    assert not errors, errors
    print("PASS actual desktop EXE WebView2: 2 cycles, 4 targets, registry text/status, zero automatic clicks and observed JS errors",flush=True)

def classics(page):
    errors = []
    page.on("pageerror",lambda e: errors.append(str(e)))
    page.wait_for_function("document.readyState==='complete' && typeof window.ClassicsRoom==='object'")
    assert page.url.startswith("https://classics-room.invalid/index.html")
    expect(page.locator("#eraRail .era-button")).to_have_count(11)
    expect(page.locator("#roomScreen")).to_be_visible()
    expect(page.locator("#robotGuide")).to_be_visible()
    expect(page.locator("#roomScreen iframe")).to_have_count(0)
    if page.locator("#guideTranscript").get_attribute("open") is None:
        page.locator("#guideTranscript summary").click()
    for cycle in (1,2):
        page.locator("#robotGuide").click()
        expect(page.locator("#historyText")).to_be_visible()
        assert page.locator("#historyText").inner_text().strip()
        expect(page.locator("#roomScreen iframe")).to_have_count(0)
        status=page.locator("#speechStatus").inner_text()
        if page.locator("#stopSpeech").is_visible():
            page.locator("#stopSpeech").click()
        expect(page.locator("#robotGuide")).to_have_attribute("aria-pressed","false")
        print("NATIVE_CLASSICS", cycle, json.dumps({"url":page.url,"speech_status":status,"iframe_count":page.locator("#roomScreen iframe").count(),"history_text_present":True,"voice_audible_verified":False},ensure_ascii=True),flush=True)
    assert not errors, errors
    print("PASS actual Classics WebView2: local content, speech state and fallback; external playback and audible voice not exercised",flush=True)

def run(mode, executable, selector, audit):
    exe = executable.resolve()
    assert exe.is_file(),exe
    with socket.socket() as probe:
        probe.bind(("127.0.0.1", 0))
        port=probe.getsockname()[1]
    with tempfile.TemporaryDirectory(prefix="zvx-native-audit-",ignore_cleanup_errors=True) as profile:
        env=os.environ.copy()
        env["WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS"]=f"--remote-debugging-address=127.0.0.1 --remote-debugging-port={port}"
        env["WEBVIEW2_USER_DATA_FOLDER"]=profile
        proc=subprocess.Popen([str(exe)],cwd=exe.parent,env=env)
        page=None
        try:
            endpoint, runtime=wait_cdp(proc,port)
            print("NATIVE_PROCESS",mode,"pid",proc.pid,"runtime",runtime,flush=True)
            with sync_playwright() as p:
                browser=p.chromium.connect_over_cdp(endpoint,timeout=30000)
                page=find_page(browser,selector)
                try:
                    audit(page)
                except Exception:
                    try: page.screenshot(path=str(EVIDENCE/(mode+"-failure.png")),full_page=True,timeout=5000)
                    except Exception: pass
                    raise
            assert proc.poll() is None,"Native application exited during audit"
        except Exception:
            collect_native_diagnostics(proc, port, profile, mode)
            raise
        finally:
            close_process(proc)
        # Chromium subprocesses may retain the isolated profile for a moment.
        time.sleep(1)

if __name__=="__main__":
    run("desktop",DIST/"ZEUVORYX.exe","#zGuideOpen",desktop)
    run("classics",DIST/"ClassicsRoom"/"ClassicsRoom.exe","#robotGuide",classics)
