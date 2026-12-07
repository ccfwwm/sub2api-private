async (page) => {
  const fs = await import('node:fs/promises');
  const { execFileSync } = await import('node:child_process');
  const helper = (await fs.readFile('C:/softworks/gpt-tools/sub2api/.playwright-mcp/monitor-admin-read.py', 'utf8')).split("m=api('admin/channel-monitors/19')")[0];
  const code = helper + "\nassert str(api('settings/public')['version']).lstrip('v')=='1.3.24'\nprint(json.dumps({'token':token,'user':api('auth/me')}))\n";
  const encoded = Buffer.from(code).toString('base64');
  const raw = execFileSync('ssh', ['-o', 'BatchMode=yes', '-o', 'ConnectTimeout=12', 'rakserver', `echo ${encoded} | base64 -d | python3 -`], { encoding: 'utf8', timeout: 60000, windowsHide: true });
  const session = JSON.parse(raw);
  await page.addInitScript(({ token, user }) => {
    if (location.origin === 'https://code.aicodeme.xyz') {
      localStorage.setItem('auth_token', token);
      localStorage.setItem('auth_user', JSON.stringify(user));
      localStorage.setItem('token_expires_at', String(Date.now() + 14 * 60 * 1000));
      localStorage.setItem('locale', 'zh');
    }
  }, session);
  await page.goto('https://code.aicodeme.xyz/admin/channels/monitor');
  await page.getByText('图片音视频分组', { exact: true }).waitFor({ timeout: 40000 });
  return { live_url: page.url(), monitor_row_visible: true, version: 'v1.3.24', credentials_recorded: false };
}
