"""AS01C visual proof: real browser, production companion bundle, stubbed native
voice/microphone/inference callbacks; does not claim physical audio or WebView2."""
import argparse
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
from prepare_companion import bundle

def prove(page, evidence=None):
    errors, requests = [], []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("request", lambda r: requests.append(r.url) if r.url.startswith(("http:", "https:")) else None)
    page.set_content('<html lang="pt"><head></head><body><main><header>ZEUVORYX</header></main></body></html>')
    page.evaluate("""() => {
      window.zvxAssistantProfileLoad=async()=>({name:'',voice:false,reminders:true});
      window.zvxAssistantVoiceRender=async()=>({status:'ready',language:'pt',wav:'AAAA'});
      window.Audio=class {constructor(){window.testAudio=this}play(){return Promise.resolve()}pause(){}load(){}removeAttribute(){}};
      window.zvxAssistantSTTStart=async()=>true;
      window.zvxAssistantSTTCancel=async()=>true;
      window.zvxAssistantSTTPoll=()=>new Promise(r=>{window.resolveMic=r});
      window.zeusCoreVerifiedFact=()=>new Promise(r=>{window.resolveFact=r});
    }""")
    page.add_script_tag(content=bundle())
    robot=page.locator("#zCompanionRobot3D")
    portrait=page.locator("#zCompanionPortrait")
    expect(robot).to_be_visible()
    expect(portrait).to_be_visible()
    page.wait_for_function("document.getElementById('zCompanionPortrait').naturalWidth>0")
    assert robot.locator(".zr-box").count()==11
    assert robot.locator(".zr-face").count()==66
    assert robot.locator(".zr-face").evaluate_all("(els)=>els.every(n=>getComputedStyle(n).transform !== 'none')")
    expect(robot).to_have_attribute("data-state","idle")
    page.locator("#zCompanionToggle").click()
    page.locator("#zCompanionName").fill("Leonardo")
    page.locator("#zCompanionUse").click()
    page.locator("#zCompanionMic").click()
    expect(robot).to_have_attribute("data-state","listening")
    if evidence: page.screenshot(path=str(evidence / "14-listening.png"))
    expect(robot.locator(".zr-head")).to_have_css("animation-name","none")
    page.wait_for_function("typeof window.resolveMic==='function'")
    page.locator("#zCompanionMicCancel").click()
    expect(robot).to_have_attribute("data-state","idle")
    page.evaluate("window.resolveMic({status:'ready',text:'late capture'})")
    expect(page.locator("#zCompanionQuestion")).to_have_value("")
    page.locator("#zCompanionQuestion").fill("Qual é a capital do Brasil?")
    page.locator("#zCompanionAsk").click()
    expect(robot).to_have_attribute("data-state","processing")
    if evidence: page.screenshot(path=str(evidence / "14-processing.png"))
    page.wait_for_function("typeof window.resolveFact==='function'")
    page.evaluate("window.resolveFact(null)")
    expect(robot).to_have_attribute("data-state","idle")
    page.locator("#zCompanionVoice").check()
    page.wait_for_function("window.testAudio && typeof window.testAudio.onplaying==='function'")
    expect(robot).to_have_attribute("data-state","idle")
    page.evaluate("window.testAudio.onplaying()")
    expect(robot).to_have_attribute("data-state","speaking")
    if evidence: page.screenshot(path=str(evidence / "14-speaking.png"))
    page.evaluate("window.testAudio.onended()")
    expect(robot).to_have_attribute("data-state","idle")
    page.locator("#zCompanionVoice").uncheck()
    if evidence: page.screenshot(path=str(evidence / "desktop.png"))
    page.set_viewport_size({"width":360,"height":740})
    for item in (robot,portrait):
        expect(item).to_be_visible()
        b=item.bounding_box()
        assert b and b["x"]>=0 and b["x"]+b["width"]<=360
    if evidence: page.screenshot(path=str(evidence / "narrow.png"))
    assert not errors,errors
    assert not requests,requests
    print("PASS: original portrait and 11 articulated six-face solids coexist; live DOM states, cancellation, stale capture refusal, reduced motion, narrow viewport, no HTTP.")

if __name__=="__main__":
    ap=argparse.ArgumentParser()
    ap.add_argument("--chromium",help="optional local Chromium executable; default Windows Edge")
    ap.add_argument("--evidence-dir",type=Path)
    args=ap.parse_args()
    if args.evidence_dir: args.evidence_dir.mkdir(parents=True,exist_ok=True)
    with sync_playwright() as p:
        opts={"executable_path":args.chromium} if args.chromium else {"channel":"msedge"}
        browser=p.chromium.launch(headless=True,**opts)
        try:
            page=browser.new_page(viewport={"width":1366,"height":900},reduced_motion="reduce")
            prove(page,args.evidence_dir)
        finally:
            browser.close()
