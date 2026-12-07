const {chromium}=require('C:/Users/ccf/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright-core');
(async()=>{
 const browser=await chromium.launch({headless:true,executablePath:'C:/Users/ccf/AppData/Local/ms-playwright/chromium-1248/chrome-win64/chrome.exe'});
 const page=await browser.newPage({viewport:{width:1440,height:1000}}),errors=[];
 page.on('pageerror',e=>errors.push(e.message));
 await page.route('**/api/v1/model-plaza',r=>r.fulfill({json:{data:{groups:[{name:'测试媒体分组',media_models:[{model:'video-public',media_type:'video',operations:['video'],duration:{default:6}}]}]}}}));
 await page.route('**/v1/media/capabilities',r=>r.fulfill({json:{models:[{model:'video-public',profile_id:'mp_fixture',media_type:'video',operations:['video'],duration:{default:6},materials:{image:{max_file_bytes:5000000},video:{},audio:{}},poll_seconds:10}]}}));
 await page.route('**/v1/sub2api/estimates',async r=>{const body=r.request().postDataJSON();await r.fulfill({json:{estimated:true,images:body.request.images?.length,videos:body.request.videos?.length,audios:body.request.audios?.length}})});
 await page.goto('http://127.0.0.1:8080/docs/imagevideo#video');
 await page.getByRole('tab',{name:'在线调试'}).click();
 await page.locator('#model option').filter({hasText:'video-public'}).waitFor({state:'attached'});
 const catalog=await page.locator('#model').inputValue();
 await page.locator('#key').fill('sk-browser-fixture');
 await page.locator('#notice').filter({hasText:'已加载 1'}).waitFor();
 await page.locator('[name=prompt]').fill('A quiet valley');
 const upload=async(kind,names,mime)=>page.locator(`[data-files=${kind}]`).setInputFiles(names.map(name=>({name,mimeType:mime,buffer:Buffer.from('fixture-data')})));
 await upload('image',['one.png','two.png'],'image/png');await page.locator('[data-upload-list=image] li').nth(1).waitFor();
 await upload('image',['three.png'],'image/png');await page.locator('[data-upload-list=image] li').nth(2).waitFor();await page.locator('[data-upload-list=image] button').first().click();
 await upload('video',['one.mp4','two.mp4'],'video/mp4');await upload('audio',['one.mp3','two.mp3'],'audio/mpeg');await page.locator('[data-upload-list=audio] li').nth(1).waitFor();
 await page.locator('#preview').click();await page.locator('#debug-log-list').filter({hasText:'参数校验与估价完成'}).waitFor();
 const result={catalog,selected:await page.locator('#model').inputValue(),imageCount:await page.locator('[data-upload-list=image] li').count(),response:await page.locator('.code code').nth(1).textContent(),errors,overflow:await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)};
 await page.screenshot({path:'.playwright-mcp/docs-ui-v1313.png',fullPage:true});await page.setViewportSize({width:390,height:844});result.mobileOverflow=await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth);await page.screenshot({path:'.playwright-mcp/docs-mobile-v1313.png',fullPage:true});console.log(JSON.stringify(result));await browser.close();
})().catch(e=>{console.error(e);process.exitCode=1});

