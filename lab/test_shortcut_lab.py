from playwright.sync_api import sync_playwright
from pathlib import Path
with sync_playwright() as pw:
 browser=pw.chromium.launch(channel='msedge',headless=True)
 for lang,label in [('pt-BR','Gerar relatório para copiar'),('en-US','Generate report for copying'),('es-ES','Generar informe para copiar')]:
  page=browser.new_page()
  page.set_default_timeout(10000)
  page.route('http*://**',lambda r:r.abort())
  page.add_init_script("""window.calls=[]; window.reportText315=async(kind,id)=>{window.calls.push(kind);return JSON.stringify({files:123})};window.exportReport=()=>window.calls.push('save');window.zSetLanguage=async()=>'%s'"""%lang)
  page.goto(Path('desktop.html').resolve().as_uri())
  page.evaluate("""async lang=>{let e=document.getElementById('zLanguage');e.value=lang;await e.onchange();document.getElementById('z315ReportSource').value='history'}""",lang)
  b=page.locator('#z315ReportShortcut')
  assert b.inner_text()==label,(lang,b.inner_text())
  b.click()
  assert page.locator('#reports315').is_visible()
  assert page.locator('#z315ReportSource').input_value()=='current'
  assert page.locator('#z315Text').input_value()=='{"files":123}',page.locator('#z315ReportStatus').inner_text()
  assert page.evaluate('calls')==['current']
  print(lang,'PASS')
  page.close()
 browser.close()
