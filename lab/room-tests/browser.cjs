const {chromium}=require("playwright"),assert=require("node:assert/strict"),path=require("node:path"),{pathToFileURL}=require("node:url");
(async()=>{const browser=await chromium.launch({headless:true});try{
const page=await browser.newPage({locale:"pt-BR",viewport:{width:1440,height:900}}),errors=[];
page.on("pageerror",e=>errors.push(e.message));
await page.addInitScript(()=>{let uttered="";Object.defineProperty(window,"SpeechSynthesisUtterance",{value:class {constructor(text){this.text=text}}});Object.defineProperty(window,"speechSynthesis",{value:{getVoices:()=>[{name:"Microsoft Maria",lang:"pt-BR",localService:true},{name:"Microsoft Jenny",lang:"en-US",localService:true},{name:"Microsoft Dalia",lang:"es-MX",localService:true}],cancel(){uttered=""},speak(u){uttered=u.text;window.__qaSpoken=u.text}}});});
await page.route("https://**/*",r=>r.fulfill({status:200,contentType:"text/html",body:"<!doctype html><p>Offline iframe fixture</p>"}));
await page.goto(pathToFileURL(path.resolve(__dirname,"../nova-sala/index.html")).href);
assert.equal(await page.locator("#resultCount").textContent(),"1–12 de 100 jogos");
assert.equal(await page.locator("iframe").count(),0);
await page.locator("#roomScreen button").click();assert.equal(await page.locator("iframe").count(),1);
await page.locator(".game").first().getByText("Assistir na TV da sala",{exact:true}).click();assert.equal(await page.locator("#roomConsole").textContent(),"Super Nintendo");assert.equal(await page.locator("iframe").count(),1);
await page.locator(".game").first().getByText("Assistir aqui",{exact:true}).click();assert.equal(await page.locator(".inline-preview iframe").count(),1);assert.equal(await page.locator("iframe").count(),1);
await page.locator(".inline-preview button").click();assert.equal(await page.locator("iframe").count(),0);
await page.locator("#robotGuide").click();assert.equal(await page.locator("dialog[open]").count(),0);assert.equal(await page.locator("#robotGuide").getAttribute("aria-pressed"),"true");assert.match(await page.evaluate(()=>window.__qaSpoken),/6,3 milhões/);
await page.locator("#stopSpeech").click();await page.locator(".game").nth(1).getByText("Assistir na TV da sala",{exact:true}).click();assert.equal(await page.locator("#roomConsole").textContent(),"PC retrô");
await page.locator("#languageSelect").selectOption("en");assert.equal(await page.locator("#tunnelTitle").textContent(),"The classics are back.");
await page.locator("#languageSelect").selectOption("es");assert.equal(await page.locator("#tunnelTitle").textContent(),"Los clásicos están de vuelta.");
await page.locator("#languageSelect").selectOption("pt");await page.locator("#eraRail button").nth(5).click();assert.equal(await page.locator("#roomConsole").textContent(),"Nintendo 64");
await page.locator("#historyOpen").click();assert.match(await page.evaluate(()=>window.__qaSpoken),/1996/);
await page.locator("#stopSpeech").click();await page.locator("#legalOpen").click();assert.equal(await page.locator("dialog[open]").count(),1);await page.locator("#legalClose").click();
await page.locator("#search").fill("Doom");assert.match(await page.locator("#resultCount").textContent(),/2 jogos/);await page.locator("#search").fill("");
for(const g of await page.evaluate(()=>window.ZEUVORYX_CATALOG)){await page.evaluate(id=>window.ClassicsRoom.selectGame(id),g.id);assert.equal(await page.locator("#gameTitle").textContent(),g.title);assert.equal(await page.locator("#roomPlay").getAttribute("href"),g.url);assert(await page.locator("iframe").count()<=1)}
await page.locator("#eraRail button").first().click();await page.locator("#nightMode").click();assert(await page.locator("#tunnelStage").evaluate(e=>e.classList.contains("night")));await page.locator("#dayMode").click();await page.screenshot({path:"classics-desktop.png",fullPage:true});await page.setViewportSize({width:390,height:844});await page.screenshot({path:"classics-mobile.png",fullPage:true});assert(await page.locator("body").evaluate(e=>e.scrollWidth<=innerWidth));assert.deepEqual(errors,[]);
console.log("PASS: 100 selection/link checks, Street Fighter SNES, PC era, one iframe, inline, robot without modal, female voice stub and stop, language switches, console history, desktop/mobile.");
}finally{await browser.close()}})().catch(e=>{console.error(e);process.exitCode=1});
