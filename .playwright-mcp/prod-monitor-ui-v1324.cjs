const fs = require('node:fs/promises');
const { execFileSync } = require('node:child_process');
const { chromium } = require('C:/Users/ccf/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
let stage = 'initialization';
(async () => {
  const helper = (await fs.readFile('C:/softworks/gpt-tools/sub2api/.playwright-mcp/monitor-admin-read.py', 'utf8')).split("m=api('admin/channel-monitors/19')")[0];
  const encoded = Buffer.from(helper + "\nassert str(api('settings/public')['version']).lstrip('v')=='1.3.24'\nprint(json.dumps({'token':token,'user':api('auth/me')}))\n").toString('base64');
  const session = JSON.parse(execFileSync('ssh', ['-o', 'BatchMode=yes', '-o', 'ConnectTimeout=12', 'rakserver', `echo ${encoded} | base64 -d | python3 -`], { encoding: 'utf8', timeout: 60000, windowsHide: true }));
  const browser = await chromium.launch({ headless: true, executablePath: 'C:/Users/ccf/AppData/Local/ms-playwright/chromium-1248/chrome-win64/chrome.exe' });
  try {
    const context = await browser.newContext({ locale: 'zh-CN', viewport: { width: 1500, height: 1100 } });
    await context.addInitScript(({ token, user }) => {
      if (location.origin === 'https://code.aicodeme.xyz') {
        localStorage.setItem('auth_token', token);
        localStorage.setItem('auth_user', JSON.stringify(user));
        localStorage.setItem('token_expires_at', String(Date.now() + 14 * 60 * 1000));
        localStorage.setItem(`admin_guide_${user.id}_${user.role}_v4_interactive`, 'true');
      }
    }, session);
    const page = await context.newPage();
    await page.goto('https://code.aicodeme.xyz/admin/channels/monitor');
    const row = page.getByRole('row').filter({ hasText: '图片音视频分组' });
    await row.waitFor({ timeout: 40000 });
    if (await page.getByText('欢迎使用 Sub2API', { exact: true }).isVisible()) await page.keyboard.press('Escape');
    const receipt = { live_url: page.url(), version: 'v1.3.24', admin_row: await row.innerText(), credentials_recorded: false };
    await page.screenshot({ path: 'C:/softworks/gpt-tools/sub2api/.playwright-mcp/production-monitor-admin-v1324.png', fullPage: true });
    stage = 'open-edit';
    await row.getByText('编辑', { exact: true }).click();
    stage = 'select-policy-model';
    await page.getByTestId('policy-model').selectOption('gemini-omni-1.1-flash');
    receipt.policy = {};
    for (const key of ['normal_latency_ms', 'request_timeout_ms', 'observation_timeout_ms']) {
      receipt.policy[key.replace('_ms', '_seconds')] = Number(await page.getByTestId('policy-'+key).inputValue());
    }
    receipt.policy.custom_prompt_present = !!await page.getByTestId('policy-prompt').inputValue();
    if (receipt.policy.normal_latency_seconds !== 300 || receipt.policy.request_timeout_seconds !== 180 || receipt.policy.observation_timeout_seconds !== 3600 || !receipt.policy.custom_prompt_present) throw new Error('Policy UI mismatch');
    stage = 'user-page';
    await page.goto('https://code.aicodeme.xyz/monitor');
    await page.getByText('图片音视频分组', { exact: true }).waitFor({ timeout: 40000 });
    receipt.user_monitor_visible = true;
    await page.screenshot({ path: 'C:/softworks/gpt-tools/sub2api/.playwright-mcp/production-monitor-user-v1324.png', fullPage: true });
    const card = page.getByRole('button').filter({ hasText: '图片音视频分组' });
    receipt.user_windows = {};
    for (const days of [7, 15, 30]) {
      stage = `user-window-${days}`;
      await page.getByRole('tab', { name: `${days} 天`, exact: true }).click();
      await card.getByText('100.00', { exact: false }).waitFor({ timeout: 30000 });
      receipt.user_windows[days] = await card.innerText();
      if (!/有效样本[：:]\s*1/.test(receipt.user_windows[days])) throw new Error('Window sample mismatch');
    }
    await card.screenshot({ path: 'C:/softworks/gpt-tools/sub2api/.playwright-mcp/production-monitor19-v1324.png' });
    await fs.writeFile('C:/softworks/gpt-tools/sub2api/.playwright-mcp/production-monitor-ui-v1324.json', JSON.stringify(receipt, null, 2));
    console.log(JSON.stringify(receipt));
  } finally { await browser.close(); }
})().catch(error => { console.error(error.name + ': browser acceptance failed at '+stage); process.exitCode = 1; });
