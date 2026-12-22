"""Exercise generated desktop DOM plus companion with test-only native response stubs."""
from pathlib import Path
import re
from playwright.sync_api import sync_playwright, expect

with sync_playwright() as p:
    browser=p.chromium.launch(channel="msedge",headless=True)
    page=browser.new_page(viewport={"width":1366,"height":900},reduced_motion="reduce")
    errors=[]; remote=[]
    page.on("pageerror",lambda e:errors.append(str(e)))
    def guard(route):
        if route.request.url.startswith(("http://","https://")):
            remote.append(route.request.url);route.abort()
        else: route.continue_()
    page.route("**/*",guard)
    page.add_init_script("""window.testProfile={name:'',voice:false,reminders:true};
window.zvxAssistantProfileLoad=async()=>window.testProfile;
window.zvxAssistantProfileSave=async p=>{window.testProfile=p;return p};
window.zvxAssistantProfileForget=async()=>{window.testProfile={name:'',voice:false,reminders:true};return true};""")
    page.goto(Path("assistant_lab/generated-companion-fixture.html").resolve().as_uri())
    greeting=page.locator("#zCompanionGreeting")
    expect(greeting).to_contain_text("Meu nome é ZEUVORYX")
    expect(page.locator("#zCompanionPortrait")).to_be_visible()
    page.wait_for_function("document.getElementById('zCompanionPortrait').naturalWidth>0")
    page.locator("#zCompanionToggle").click()
    page.locator("#zCompanionName").fill("Leonardo")
    page.locator("#zCompanionRemember").check()
    page.locator("#zCompanionUse").click()
    expect(greeting).to_contain_text("Leonardo")
    expect(page.locator("#zCompanionProfileStatus")).to_contain_text("Perfil salvo")
    assert page.evaluate("window.testProfile.name")=="Leonardo"
    expect(page.locator("#zCompanionVoice")).not_to_be_checked()
    q=page.locator("#zCompanionQuestion")
    q.fill("Como funciona o ClamAV?")
    page.locator("#zCompanionAsk").click()
    expect(page.locator("#zCompanionAnswer")).to_contain_text("motor antivírus externo")
    expect(page.locator("#zCompanionSource")).to_contain_text("docs.clamav.net")
    q.fill("Como faço varredura completa?")
    page.locator("#zCompanionGuide").click()
    expect(page.locator("#start")).to_have_class(re.compile(r".*zGuideTarget.*"))
    page.locator("#zGuideClose").click()
    page.evaluate("""window.zvxAssistantObserve({running:true,done:false,report:{scan_id:'native-fixture',scan_mode:'full',partial:true,heuristic_alerts:1,findings:[{path:'C:/private/secret.txt'}]}})""")
    expect(page.locator("#zCompanionEvents")).to_contain_text("em andamento")
    expect(page.locator("#zCompanionEvents")).to_contain_text("não confirma vírus")
    assert "secret.txt" not in page.locator("#zCompanion").inner_text()
    page.evaluate("""window.zvxAssistantObserve({running:false,done:true,report:{scan_id:'native-fixture',scan_mode:'full',partial:true,cancelled:true,finished:new Date().toISOString(),heuristic_alerts:1}})""")
    expect(page.locator("#zCompanionEvents")).to_contain_text("cancelada")
    page.evaluate("""window.zvxAssistantObserve({running:false,done:true,report:{scan_id:'native-fixture-2',scan_mode:'full',partial:true,finished:new Date().toISOString()}})""")
    expect(page.locator("#zCompanionEvents")).to_contain_text("A cobertura foi parcial")
    assert "todos os arquivos estão seguros" not in page.locator("#zCompanionStatus").inner_text()
    page.locator("#zCompanionForget").click()
    expect(greeting).to_contain_text("Meu nome")
    assert page.evaluate("window.testProfile.name")==""
    assert not remote,remote
    assert not errors,errors
    print("PASS: original robot asset, consent, profile save/forget stubs, FAQ, guide, real-schema events, privacy and no HTTP")
    # Room uses existing original rig, separate process in product: check display identity only.
    page.goto(Path("lab/nova-sala/index.html").resolve().as_uri())
    expect(page.locator(".robot-name")).to_contain_text("ZEUVORYX")
    for locale in ("en","es","pt"):
        page.locator("#languageSelect").select_option(locale)
        expect(page.locator(".robot-name")).to_contain_text("ZEUVORYX")
    expect(page.locator(".guide-live strong")).to_have_text("ZEUVORYX")
    assert not errors,errors
    print("PASS: same ZEUVORYX identity in Classics PT/EN/ES; no media playback exercised")
    browser.close()
