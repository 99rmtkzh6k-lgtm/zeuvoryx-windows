from pathlib import Path
import sys
import mimetypes
from urllib.parse import urlsplit, unquote
from playwright.sync_api import sync_playwright

root=Path(__file__).resolve().parent
with sync_playwright() as p:
    browser=p.chromium.launch(channel='msedge') if sys.platform=='win32' else p.chromium.launch(executable_path='/usr/bin/chromium')
    page=browser.new_page(accept_downloads=True)
    external=[];errors=[]
    def serve(route):
        u=urlsplit(route.request.url)
        if u.hostname!='classics-room.invalid':
            external.append(route.request.url);route.abort();return
        f=(root/unquote(u.path.removeprefix('/gallery/'))).resolve()
        if not f.is_relative_to(root) or not f.is_file():route.abort();return
        route.fulfill(status=200,body=f.read_bytes(),content_type=mimetypes.guess_type(f.name)[0] or 'application/octet-stream')
    page.route('**/*',serve)
    page.on('pageerror',lambda e:errors.append(str(e)))
    page.goto('https://classics-room.invalid/gallery/index.html?lang=pt')
    assert page.locator('#collection article').count()>=12
    assert page.locator('#count').inner_text()==f"{page.locator('#collection article').count()} obras disponíveis"
    first=page.locator('#collection article').first
    first.locator('button').click()
    assert page.locator('#viewer').is_visible()
    page.locator('#large').evaluate('(i)=>i.decode()')
    assert page.locator('#large').evaluate('(i)=>i.naturalWidth')>1000
    title=page.locator('#artTitle').inner_text()
    page.locator('#next').click()
    assert page.locator('#artTitle').inner_text()!=title
    page.locator('#close').click()
    assert not page.locator('#viewer').is_visible()
    page.locator('#lang').select_option('en')
    assert page.locator('#title').inner_text()=='Gallery of Olympus'
    page.locator('#lang').select_option('es')
    assert page.locator('#title').inner_text()=='Galería del Olimpo'
    assert not errors,errors
    assert not external,external
    browser.close()
print('PASS: Gallery renders local art, enlarged view, next, close, three languages, zero external requests.')
