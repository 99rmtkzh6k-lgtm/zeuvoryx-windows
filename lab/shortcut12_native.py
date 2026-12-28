import sys, os, json
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

port, raw = sys.argv[1:]
out = Path(os.environ["SHORTCUT12_OUT"])
with sync_playwright() as pw:
    browser = pw.chromium.connect_over_cdp("http://127.0.0.1:" + port, timeout=15000)
    pages = [p for ctx in browser.contexts for p in ctx.pages if p.locator("#z315ReportShortcut").count()]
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
        p.wait_for_function("() => document.getElementById('z315Text').value || document.getElementById('z315ReportStatus').textContent")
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
