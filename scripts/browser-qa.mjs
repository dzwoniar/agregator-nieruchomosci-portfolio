import assert from 'node:assert/strict';
import { mkdir } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { join } from 'node:path';
import { performance } from 'node:perf_hooks';

const require = createRequire(import.meta.url);
const { chromium, firefox } = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const base = process.env.CATALOG_TEST_URL || 'http://127.0.0.1:8080';
const out = process.env.CATALOG_MEDIA_DIR || './demo-media';
const chrome = () => chromium.launch({ executablePath: process.env.CATALOG_CHROME_PATH });
const card = (page, id) => page.locator(`[data-property-id="${id}"]`);
const back = (page) => page.getByRole('link', { name: 'Wróć do katalogu' }).click();
const checkCount = (page, count) => page.waitForFunction(
  (value) => document.querySelector('[data-unread]')?.dataset.unread === String(value), count,
);

async function saveSearch(page) {
  await page.getByLabel('Dzielnica').selectOption('Wola');
  await page.getByLabel('Budżet do (zł)').fill('700000');
  await page.getByLabel('Liczba pokoi').fill('2');
  await page.getByRole('button', { name: 'Pokaż mieszkania' }).click();
  await page.getByLabel('Nazwa wyszukiwania').fill('Wola do 700 tys.');
  await page.getByRole('button', { name: 'Zapisz bieżące filtry' }).click();
  await page.getByRole('link', { name: 'Wola do 700 tys.', exact: true }).waitFor();
}

async function importStep(page, completedSteps) {
  await page.getByRole('button', { name: 'Importuj następną paczkę' }).click();
  await page.waitForFunction(
    (value) => document.querySelector('#demo-panel')?.dataset.demoStep === String(value), completedSteps,
  );
}

async function openBaselineCard(page) {
  await card(page, 'A-101').getByRole('link').click();
}

async function checkLayout(page, accessibilityAudit = true) {
  assert(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    `horizontal overflow at ${page.viewportSize().width}px`);
  if (process.env.AXE_MODULE && accessibilityAudit) {
    await page.addScriptTag({ path: process.env.AXE_MODULE });
    const violations = await page.evaluate(async () => (
      await window.axe.run({ runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'] })
    ).violations.map(({ id }) => id));
    assert.deepEqual(violations, []);
  }
}

async function verifyBrowser(browser, label, accessibilityAudit = true) {
  for (const width of [360, 1440]) {
    const context = await browser.newContext({ viewport: { width, height: 800 } });
    try {
      const page = await context.newPage();
      await page.goto(base);
      await page.keyboard.press('Tab');
      assert(await page.evaluate(() => document.activeElement.matches(':focus-visible')));
      await checkLayout(page, accessibilityAudit);
      await saveSearch(page);
      await importStep(page, 1);
      await openBaselineCard(page);
      assert((await page.locator('main').innerText()).includes('15 000 zł'));
      await checkLayout(page, accessibilityAudit);
      await back(page);
      await importStep(page, 2);
      await checkCount(page, 1);
      await page.getByRole('link', { name: 'Alerty (1)' }).click();
      await checkLayout(page, accessibilityAudit);
      await page.getByRole('button', { name: 'Otwórz kartę' }).click();
      assert((await page.locator('main').innerText()).includes('680 000 zł'));
      console.log(`${label} ${browser.version()} at ${width}px: catalog, card, inbox, keyboard focus and layout verified.`);
    } finally { await context.close(); }
  }
}

async function verify() {
  const c = await chrome();
  try {
    await verifyBrowser(c, 'Chromium');
    const context = await c.newContext({ javaScriptEnabled: false });
    try {
      const page = await context.newPage();
      await page.goto(base);
      await saveSearch(page);
      await page.getByRole('button', { name: 'Importuj następną paczkę' }).click();
      for (let attempt = 0; attempt < 15; attempt++) {
        if (await page.locator('#demo-panel').getAttribute('data-demo-step') === '1') break;
        await new Promise((resolve) => setTimeout(resolve, 100));
        await page.reload();
      }
      assert.equal(await page.locator('#demo-panel').getAttribute('data-demo-step'), '1');
      assert((await card(page, 'A-101').innerText()).includes('675 000 zł'));
      console.log('Forms and manual refresh worked with JavaScript disabled.');
    } finally { await context.close(); }
  } finally { await c.close(); }
  const f = await firefox.launch();
  try { await verifyBrowser(f, 'Firefox', false); } finally { await f.close(); }
}

async function latency() {
  const browser = await chrome();
  const samples = [];
  try {
    for (let run = 0; run < 33; run++) {
      const context = await browser.newContext();
      try {
        const page = await context.newPage();
        await page.goto(base);
        await saveSearch(page);
        // Prepare step zero outside of the measured click and refresh interval.
        const csrf = await page.locator('#demo-panel input[name=csrf]').inputValue();
        const response = await page.request.post(base + '/demo/import', { form: { step: '0', csrf } });
        assert(response.ok());
        await page.waitForFunction(async () => (
          await (await fetch('/demo/status')).text()
        ).includes('data-demo-step="1"'), undefined, { polling: 50 });
        await page.reload();
        const start = performance.now();
        await importStep(page, 2);
        await checkCount(page, 1);
        if (run >= 3) samples.push((performance.now() - start) / 1000);
      } finally { await context.close(); }
    }
  } finally { await browser.close(); }
  const p95 = samples.sort((a, b) => a - b)[Math.ceil(samples.length * .95) - 1];
  console.log(`Click to visible alert (2-record JSON fixture): ${samples.length} runs, p95=${p95.toFixed(3)}s`);
  assert(p95 <= 6);
}

async function capture() {
  await mkdir(out, { recursive: true });
  const browser = await chrome();
  const size = { width: 1280, height: 800 };
  const context = await browser.newContext({ viewport: size, recordVideo: { dir: out, size } });
  const page = await context.newPage();
  const pause = (seconds) => page.waitForTimeout(seconds * 1000);
  const video = page.video();
  try {
    try {
      await page.goto(base);
      await pause(6);
      await saveSearch(page);
      await pause(8);
      await importStep(page, 1);
      await openBaselineCard(page);
      await page.screenshot({ path: join(out, 'demo-card.png') });
      await pause(13);
      await back(page);
      await importStep(page, 2);
      await checkCount(page, 1);
      await pause(8);
      await page.getByRole('link', { name: 'Alerty (1)' }).click();
      await pause(12);
      await page.getByRole('button', { name: 'Otwórz kartę' }).click();
      await pause(6);
      await back(page);
      await importStep(page, 3);
      await openBaselineCard(page);
      await pause(8);
      await back(page);
      await importStep(page, 4);
      await openBaselineCard(page);
      await pause(10);
      await back(page);
      await importStep(page, 5);
      await page.goto(base + '/mieszkania/A-101');
      await pause(9);
    } finally {
      await context.close();
    }
    await video.saveAs(join(out, 'walkthrough.webm'));
    const autoFile = await video.path();
    if (autoFile !== join(out, 'walkthrough.webm')) await video.delete();
  } finally {
    await browser.close();
  }
}

const mode = process.argv[2];
if (mode === 'verify') await verify();
else if (mode === 'latency') await latency();
else if (mode === 'capture') await capture();
else throw new Error('Usage: node scripts/browser-qa.mjs verify|latency|capture');
