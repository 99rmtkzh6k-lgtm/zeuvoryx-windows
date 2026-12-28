import sys, os, json, time, urllib.request, urllib.error
sys.stdout.reconfigure(encoding='utf-8', errors='backslashreplace')
sys.stderr.reconfigure(encoding='utf-8', errors='backslashreplace')
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

port, raw = sys.argv[1:]
out = Path(os.environ["SHORTCUT12_OUT"])
with sync_playwright() as pw:
    # The production heartbeat can precede startup of the diagnostic CDP listener.
    # Wait for the real loopback listener, not for a simulated page or binding.
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    deadline = time.monotonic() + 18
    endpoint = None
    while time.monotonic() < deadline and endpoint is None:
        for host in ("127.0.0.1", "[::1]"):
            candidate = "http://" + host + ":" + port
            try:
                with opener.open(candidate + "/json/version", timeout=0.7) as response:
                    info = json.load(response)
                if info.get("webSocketDebuggerUrl"):
                    endpoint = candidate
                    break
            except (OSError, urllib.error.URLError, ValueError):
                pass
        if endpoint is None:
            time.sleep(0.25)
    if endpoint is None:
        # Record whether the owned WebView process was given the requested flag,
        # without printing other process command lines or introducing product code.
        import subprocess
        command = ("Get-CimInstance Win32_Process -Filter \"Name='msedgewebview2.exe'\" | "
                   "ForEach-Object { [PSCustomObject]@{Pid=$_.ProcessId;Parent=$_.ParentProcessId;"
                   "ExpectedPort=($_.CommandLine -match '--remote-debugging-port=" + port + "(\\s|$)');"
                   "HasDebugPort=($_.CommandLine -match '--remote-debugging-port=')} } | ConvertTo-Json -Compress")
        probe = subprocess.run(["powershell.exe","-NoProfile","-Command",command],capture_output=True,timeout=8)
        (out/"12-cdp-diagnostic.txt").write_bytes(probe.stdout + b"\n" + probe.stderr)
        raise RuntimeError("CDP diagnostic loopback listener unavailable after real UI heartbeat")
    browser = pw.chromium.connect_over_cdp(endpoint, timeout=15000)
    deadline = time.monotonic() + 10
    pages = []
    while time.monotonic() < deadline and not pages:
        pages = [p for ctx in browser.contexts for p in ctx.pages if p.locator("#z315ReportShortcut").count()]
        if not pages: time.sleep(0.25)
    assert len(pages) == 1, "Expected one running desktop with shortcut"
    p = pages[0]
    p.set_default_timeout(12000)
    area = p.locator("#z315Text")
    status = p.locator("#z315ReportStatus")
    try:
        button = p.locator("#z315ReportShortcut")
        expect(button).to_be_visible()
        expect(area).to_have_value("")
        assert p.evaluate("typeof window.reportText315 === 'function'"), "native binding missing"
        button.scroll_into_view_if_needed()
        p.screenshot(path=out/"12-atalho.png")
        print("12.4 clicking overview shortcut", flush=True)
        button.click()
        expect(p.locator("#reports315")).to_be_visible()
        expect(p.locator("#z315ReportSource")).to_have_value("current")
        print("12.5 waiting for reportText315(current)", flush=True)
        expect(area).not_to_have_value("", timeout=12000)
        value = area.input_value()
        assert value, status.inner_text()
        report = json.loads(value)
        expect(status).to_contain_text("Cobertura de arquivos")
        expect(status).to_contain_text("Cobertura comportamental (Sysmon)")
        if report["behavior_coverage"] == "unavailable":
            expect(status).to_contain_text(report["behavior_problem"])
        if report["file_coverage_accounting"] == "unconfirmed":
            expect(status).to_contain_text("contabilização não confirmada")
        status.scroll_into_view_if_needed()
        p.screenshot(path=out/"12-cobertura.png")
        Path(raw).write_text(value, encoding="utf-8")
        area.scroll_into_view_if_needed()
        p.screenshot(path=out/"12-relatorio.png")
    except Exception:
        print("Report status:", status.all_text_contents(), flush=True)
        p.screenshot(path=out/"12-falha.png")
        raise
