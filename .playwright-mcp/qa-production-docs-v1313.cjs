const {chromium}=require('C:/Users/ccf/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright-core');
(async()=>{
 const browser=await chromium.launch({headless:true,executablePath:'C:/Users/ccf/AppData/Local/ms-playwright/chromium-1248/chrome-win64/chrome.exe'});
 try{
  const page=await browser.newPage({viewport:{width:1440,height:1000}}),errors=[];
  page.on('pageerror',e=>errors.push(e.message));
  await page.goto('https://code.aicodeme.xyz/docs/imagevideo#video');
  await page.getByRole('tab',{name:'在线调试'}).click();
  await page.waitForFunction(()=>document.querySelectorAll('#model option').length>1);
  const options=await page.locator('#model option').allTextContents();
  await page.locator('#model').selectOption({index:1});
  const selected=await page.locator('#model option:checked').textContent();
  const inputs=await page.locator('[data-files]').evaluateAll(items=>items.map(i=>({kind:i.dataset.files,multiple:i.multiple})));
  const desktopOverflow=await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth);
  await page.screenshot({path:'.playwright-mcp/production-docs-desktop-v1313.png',fullPage:true});
  await page.setViewportSize({width:390,height:844});
  const mobileOverflow=await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth);
  await page.screenshot({path:'.playwright-mcp/production-docs-mobile-v1313.png',fullPage:true});
  if(errors.length||desktopOverflow||mobileOverflow||!inputs.length||inputs.some(i=>!i.multiple))throw Error('Production docs UI verification failed');
  console.log(JSON.stringify({origin:'https://code.aicodeme.xyz',modelOptions:options.length-1,selected,inputs,desktopOverflow,mobileOverflow,pageErrors:errors,apiKeyProvided:false,newPaidSubmissions:0}));
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
