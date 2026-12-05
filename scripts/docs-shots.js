// Pasa a PNG las pantallas del instalador que arma TestScreenshots
// (internal/tui/shots_test.go). Uso: node scripts/docs-shots.js <html> <png>
const { chromium } = require("playwright");
const fs = require("fs");
const path = require("path");

(async () => {
  const [src, out] = process.argv.slice(2);
  fs.mkdirSync(out, { recursive: true });
  const browser = await chromium.launch();
  const page = await browser.newPage({ deviceScaleFactor: 2, viewport: { width: 1400, height: 1400 } });
  for (const f of fs.readdirSync(src).filter((f) => f.endsWith(".html"))) {
    await page.goto("file://" + path.resolve(src, f));
    await page.evaluate(() => document.fonts.ready);
    await page.locator(".win").screenshot({ path: path.join(out, f.replace(/\.html$/, ".png")), omitBackground: true });
    console.log(path.join(out, f.replace(/\.html$/, ".png")));
  }
  await browser.close();
})();
