# Mini App testing in Studio

Open **Mini App test console**, select a virtual bot, load settings, and select a synthetic user. Authorize an exact canonical URL such as `http://127.0.0.1:3000/app` (a separate origin from Studio). Authorization is local, per bot, in memory, and cleared by snapshot restore. Studio does not fetch, embed or navigate the app.

Generate a launch manifest with platform, theme, viewport, start parameter and optional auth date. The summary excludes signed init data; reveal it explicitly only for local test debugging. CloudStorage set/get/list/remove and sendData fixtures call the real scoped runtime. Use only synthetic data.

## Execute the real application

Use the existing optional Node Chromium runner with a trusted local fixture and a Playwright Browser. From the source checkout, with Playwright installed in your test project, the following illustrates the API (adapt import paths for your checkout):

```js
import { chromium } from 'playwright';
import { Sandbox } from './sdk/node/index.mjs';
import { launchMiniAppBrowser } from './sdk/node/browser.mjs';

// config is the private machine-readable startup config of the selected
// local bot. Never commit it or include real Telegram credentials.
const sandbox = await Sandbox.attach(config);
const browser = await chromium.launch({ headless: false });
const url = 'http://127.0.0.1:3000/app';
let session;
try {
  // Approve this exact URL in Studio for the same bot first.
  session = await launchMiniAppBrowser(sandbox, browser, {
    userId: 100001, url,
    launchOptions: { platform: 'ios', colorScheme: 'dark' }
  });
  console.log(await session.state());
  // Drive the fixture with your own Playwright assertions.
  // await session.clickMainButton();
  // await session.flushData();
} finally {
  await session?.close();
  await browser.close();
  await sandbox.stop();
}
```

This runner installs the local WebApp bridge before app code, restricts network requests and navigation, and keeps control credentials in the trusted host. It is intended for trusted fixture applications, not as a general isolation sandbox for hostile code. The Studio console is not an embedded browser or a full Telegram client. Existing Chromium bridge coverage and the new Studio console test are separate. New Studio CI results pending.
