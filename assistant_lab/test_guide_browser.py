"""Headless Edge: generated desktop DOM, simulated page navigation only."""
from pathlib import Path
import re
from playwright.sync_api import sync_playwright, expect

with sync_playwright() as p:
    browser = p.chromium.launch(channel="msedge", headless=True)
    page = browser.new_page(viewport={"width": 1366, "height": 900}, reduced_motion="reduce")
    errors = []
    remote = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    def guard(route):
        if route.request.url.startswith(("http://", "https://")):
            remote.append(route.request.url)
            route.abort()
        else:
            route.continue_()
    page.route("**/*", guard)
    page.goto(Path("assistant_lab/generated-guide-fixture.html").resolve().as_uri())
    page.locator("#zGuideOpen").click()
    msg=page.locator("#zGuideMessage")
    def ask(q):
        page.locator("#zGuideQuestion").fill(q)
        page.locator("#zGuideAsk").click()
    full=page.locator("#start")
    quick=page.locator("#quick")
    ask("Como faço uma varredura completa?")
    expect(full).to_have_class(re.compile(r".*zGuideTarget.*"))
    expect(msg).to_contain_text("indisponível")
    assert page.evaluate("window.guideTestClicks")==0
    page.evaluate("document.getElementById('start').disabled=false;document.getElementById('quick').disabled=false")
    ask("Como faço uma varredura completa?")
    expect(msg).to_contain_text("destacado")
    quick.hover()
    expect(msg).to_contain_text("Ainda não")
    full.hover()
    expect(msg).to_contain_text("Isso mesmo")
    assert page.evaluate("window.guideTestClicks")==0
    # An artificial click must NOT be acknowledged as a genuine selection.
    page.evaluate("document.querySelector('#start').dispatchEvent(new MouseEvent('click',{bubbles:true}))")
    expect(full).to_have_class(re.compile(r".*zGuideTarget.*"))
    assert page.evaluate("window.guideTestClicks")==1
    full.click()
    expect(msg).to_contain_text("Você selecionou")
    assert page.evaluate("window.guideTestClicks")==2
    expect(page.locator(".zGuideTarget")).to_have_count(0)
    print("PASS: disabled, incorrect and correct hover, genuine click only")
    page.locator('nav button[data-page="alerts"]').click()
    expect(full).to_be_hidden()
    ask("varredura completa")
    route=page.locator('nav button[data-page="overview"]')
    expect(route).to_have_class(re.compile(r".*zGuideTarget.*"))
    expect(msg).to_contain_text("item")
    route.click()
    expect(full).to_have_class(re.compile(r".*zGuideTarget.*"))
    expect(full).to_be_visible()
    print("PASS: route through actual sidebar to target")
    # Reorder a real navigation item, then verify index is recomputed.
    quarantine=page.locator('nav button[data-page="quarantine"]')
    page.evaluate("let n=document.querySelector('nav');n.prepend(n.querySelector('[data-page=quarantine]'))")
    ask("onde está a quarentena?")
    expect(quarantine).to_have_class(re.compile(r".*zGuideTarget.*"))
    expect(msg).to_contain_text("item 1")
    quarantine.focus()
    expect(msg).to_contain_text("Isso mesmo")
    print("PASS: dynamic position and keyboard focus")
    ask("<script>window.evil=true</script>")
    expect(msg).to_contain_text("Não reconheci")
    expect(page.locator(".zGuideTarget")).to_have_count(0)
    assert page.evaluate("typeof window.evil")== "undefined"
    page.evaluate("document.documentElement.lang='en-US'")
    expect(page.locator("#zGuideTitle")).to_have_text("How can I help?")
    ask("full scan")
    expect(msg).to_contain_text("Find the highlighted")
    page.evaluate("document.documentElement.lang='es-ES'")
    expect(page.locator("#zGuideTitle")).to_have_text("¿Cómo puedo ayudarte?")
    page.evaluate("document.documentElement.lang='pt-BR'")
    route.click()
    ask("varredura completa")
    ms=page.evaluate("""() => {const a=document.querySelector('#start'),b=document.querySelector('#quick');const t=performance.now();for(let i=0;i<1000;i++){(i%2?a:b).dispatchEvent(new PointerEvent('pointerover',{bubbles:true}));}return performance.now()-t;}""")
    print(f"PASS: 1000 simulated hover events; elapsed_ms={ms:.1f}")
    assert ms < 5000
    expect(page.locator("#zGuideVoice")).not_to_be_checked()
    assert page.evaluate("window.guideTestClicks")==2
    page.locator("#zGuideClose").click()
    expect(page.locator(".zGuideTarget")).to_have_count(0)
    expect(page.locator("#zGuidePanel")).to_be_hidden()
    assert not errors, errors
    assert not remote, remote
    print("PASS: multilingual, injection rejected, no HTTP requests, close clears target")
    browser.close()
