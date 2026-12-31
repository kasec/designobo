#!/usr/bin/env node
/**
 * Designobo 1:1 Parity Screen Capture CLI
 *
 * Captures the real rendered DOM + inlined CSS from any running web app using
 * Playwright/Chromium, stamps git commit provenance (<meta name="designobo:*">),
 * and optionally pushes each screen straight to a Designobo server.
 *
 * Because Chromium renders the real app and serializes the exact DOM + styles,
 * visual fidelity is model-independent (1:1 parity regardless of LLM).
 *
 * Usage:
 *   node scripts/capture-screens.mjs \
 *     --url http://localhost:3000 \
 *     --repo /path/to/app \
 *     --route /=home.html \
 *     --route /inventory=inventory.html \
 *     --push http://localhost:8080 \
 *     --project my-project
 *
 *   # Or with interactive state steps via a manifest JSON:
 *   node scripts/capture-screens.mjs \
 *     --url http://localhost:3000 \
 *     --repo /path/to/app \
 *     --manifest capture-manifest.json \
 *     --out ./projects/my-project/screens \
 *     --push https://design.example.com \
 *     --project my-project
 */

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';

function printUsage() {
  console.log(`Designobo 1:1 Parity Screen Capture CLI

Options:
  --url <origin>          Base URL of the running app (required, e.g. http://localhost:3000)
  --repo <dir>            Path to the source git repository (default: cwd)
  --route <path=file>     Route and output screen name (repeatable, e.g. /=pos-terminal.html)
  --manifest <file.json>  JSON file listing screens + optional Playwright steps
  --out <dir>             Write captured .html files to this directory
  --push <designobo-url>  Push captured screens to Designobo via PUT /api/projects/:id/screens/:name
  --project <id>          Target Designobo project ID (required with --push)
  --token <bearer>        Bearer token (defaults to $DESIGNOBO_API_TOKEN)
  --viewport <WxH>        Capture viewport (default: 1280x800)
  --color-scheme <mode>   light | dark | no-preference (default: light)
  --wait-ms <ms>          Extra settle time after networkidle (default: 350)
  --help                  Show this help
`);
}

function parseArgs(argv) {
  const opts = {
    url: '',
    repo: process.cwd(),
    routes: [],
    manifest: '',
    out: '',
    push: '',
    project: '',
    token: process.env.DESIGNOBO_API_TOKEN || '',
    viewport: { width: 1280, height: 800 },
    colorScheme: 'light',
    waitMs: 350,
  };

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    const next = () => {
      if (i + 1 >= argv.length) throw new Error(`Missing value for ${arg}`);
      return argv[++i];
    };
    switch (arg) {
      case '--help':
      case '-h':
        printUsage();
        process.exit(0);
      case '--url':
        opts.url = next().replace(/\/+$/, '');
        break;
      case '--repo':
        opts.repo = path.resolve(next());
        break;
      case '--route': {
        const spec = next();
        const eq = spec.indexOf('=');
        if (eq === -1) {
          const cleanSlug = spec.replace(/^\/+|\/+$/g, '').replace(/[^a-zA-Z0-9_-]+/g, '-') || 'index';
          opts.routes.push({ route: spec.startsWith('/') ? spec : '/' + spec, name: `${cleanSlug}.html` });
        } else {
          const r = spec.slice(0, eq).trim() || '/';
          let n = spec.slice(eq + 1).trim();
          if (!n.endsWith('.html')) n += '.html';
          opts.routes.push({ route: r.startsWith('/') ? r : '/' + r, name: n });
        }
        break;
      }
      case '--manifest':
        opts.manifest = path.resolve(next());
        break;
      case '--out':
        opts.out = path.resolve(next());
        break;
      case '--push':
        opts.push = next().replace(/\/+$/, '');
        break;
      case '--project':
        opts.project = next();
        break;
      case '--token':
        opts.token = next();
        break;
      case '--viewport': {
        const [w, h] = next().toLowerCase().split('x').map(Number);
        if (!w || !h) throw new Error('Invalid --viewport format; expected WxH (e.g. 1280x800)');
        opts.viewport = { width: w, height: h };
        break;
      }
      case '--color-scheme':
        opts.colorScheme = next();
        break;
      case '--wait-ms':
        opts.waitMs = Number(next()) || 0;
        break;
      default:
        throw new Error(`Unknown argument: ${arg}`);
    }
  }

  if (!opts.url) throw new Error('--url is required');
  if (opts.push && !opts.project) throw new Error('--project is required when using --push');
  if (!opts.out && !opts.push) throw new Error('Specify at least one output target: --out <dir> and/or --push <url>');

  if (opts.manifest) {
    const raw = JSON.parse(fs.readFileSync(opts.manifest, 'utf8'));
    const list = Array.isArray(raw) ? raw : raw.screens || [];
    for (const item of list) {
      if (!item.name) throw new Error('Manifest entry missing "name"');
      opts.routes.push({
        route: item.route || '/',
        state: item.state || '',
        name: item.name.endsWith('.html') ? item.name : `${item.name}.html`,
        title: item.title || '',
        waitFor: item.waitFor || '',
        viewport: item.viewport || null,
        colorScheme: item.colorScheme || '',
        steps: Array.isArray(item.steps) ? item.steps : [],
      });
    }
  }

  if (opts.routes.length === 0) {
    opts.routes.push({ route: '/', name: 'index.html' });
  }

  return opts;
}

function runGit(repoDir, args) {
  try {
    return execFileSync('git', ['-C', repoDir, ...args], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim();
  } catch {
    return '';
  }
}

function normalizeRemote(remoteUrl, repoDir) {
  if (!remoteUrl) {
    return { repo: path.basename(repoDir), repoUrl: '' };
  }
  const cleaned = remoteUrl.replace(/\.git$/, '');
  const sshMatch = cleaned.match(/^git@([^:]+):(.+)$/);
  if (sshMatch) {
    return { repo: sshMatch[2], repoUrl: `https://${sshMatch[1]}/${sshMatch[2]}` };
  }
  try {
    const u = new URL(cleaned);
    const repoPath = u.pathname.replace(/^\/+/, '');
    return { repo: repoPath || path.basename(repoDir), repoUrl: `${u.protocol}//${u.host}/${repoPath}` };
  } catch {
    return { repo: cleaned, repoUrl: '' };
  }
}

function readGitProvenance(repoDir) {
  const commit = runGit(repoDir, ['rev-parse', 'HEAD']);
  const branch = runGit(repoDir, ['rev-parse', '--abbrev-ref', 'HEAD']);
  const commitDate = runGit(repoDir, ['show', '-s', '--format=%cI', 'HEAD']);
  const commitTitle = runGit(repoDir, ['show', '-s', '--format=%s', 'HEAD']);
  const remoteUrl = runGit(repoDir, ['remote', 'get-url', 'origin']);
  const status = runGit(repoDir, ['status', '--porcelain']);
  const { repo, repoUrl } = normalizeRemote(remoteUrl, repoDir);

  return {
    repo,
    repoUrl,
    branch,
    commit,
    commitDate,
    commitTitle,
    dirty: status.length > 0,
    captureMode: 'live-dom',
    inferredAt: new Date().toISOString(),
  };
}

async function loadPlaywright(repoDir) {
  const candidates = [];
  if (process.env.PLAYWRIGHT_PATH) {
    candidates.push(process.env.PLAYWRIGHT_PATH);
  }
  const searchDirs = [repoDir, process.cwd()];
  for (const dir of searchDirs) {
    for (const pkg of ['playwright', 'playwright-core', '@playwright/test']) {
      const pkgDir = path.join(dir, 'node_modules', pkg);
      if (fs.existsSync(pkgDir)) {
        candidates.push(pkgDir);
      }
    }
  }

  for (const candidate of candidates) {
    try {
      const req = createRequire(path.join(candidate, 'package.json'));
      const mod = req(candidate);
      if (mod?.chromium) return mod;
    } catch {
      try {
        const mod = await import(pathToFileURL(candidate).href);
        if (mod?.chromium || mod?.default?.chromium) return mod.chromium ? mod : mod.default;
      } catch {
        // try next candidate
      }
    }
  }

  for (const pkg of ['playwright', 'playwright-core']) {
    try {
      const mod = await import(pkg);
      if (mod?.chromium || mod?.default?.chromium) return mod.chromium ? mod : mod.default;
    } catch {
      // try next
    }
  }

  throw new Error(
    `Could not locate Playwright in ${repoDir}/node_modules or current environment. ` +
      `Install it in the target repo (npm i -D playwright) or set PLAYWRIGHT_PATH.`
  );
}

function escapeAttr(val) {
  return String(val ?? '')
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

function buildMetaTags(prov, route) {
  const entries = [
    ['designobo:repo', prov.repo],
    ['designobo:repo-url', prov.repoUrl],
    ['designobo:branch', prov.branch],
    ['designobo:commit', prov.commit],
    ['designobo:commit-date', prov.commitDate],
    ['designobo:commit-title', prov.commitTitle],
    ['designobo:route', route],
    ['designobo:capture-mode', prov.captureMode],
    ['designobo:inferred-at', prov.inferredAt],
    ['designobo:dirty', prov.dirty ? 'true' : ''],
  ].filter(([, v]) => Boolean(v));

  return entries.map(([k, v]) => `  <meta name="${k}" content="${escapeAttr(v)}">`).join('\n');
}

async function runSteps(page, steps) {
  for (const step of steps) {
    if (step.click) {
      await page.locator(step.click).first().click();
    }
    if (step.fill && step.value !== undefined) {
      await page.locator(step.fill).first().fill(String(step.value));
    }
    if (step.select && step.value !== undefined) {
      await page.locator(step.select).first().selectOption(step.value);
    }
    if (step.check) {
      await page.locator(step.check).first().check();
    }
    if (step.uncheck) {
      await page.locator(step.uncheck).first().uncheck();
    }
    if (step.press) {
      await page.keyboard.press(step.press);
    }
    if (step.evaluate) {
      await page.evaluate(step.evaluate);
    }
    if (step.waitFor) {
      await page.locator(step.waitFor).first().waitFor({ state: 'visible', timeout: 10000 });
    }
    if (step.waitMs) {
      await page.waitForTimeout(Number(step.waitMs));
    }
  }
}

async function capturePageSnapshot(page, titleOverride) {
  return page.evaluate(async ({ titleOverride: customTitle }) => {
    const resolveUrl = (raw, base) => {
      try {
        return new URL(raw, base).href;
      } catch {
        return raw;
      }
    };

    const rewriteCssUrls = (cssText, baseHref) =>
      cssText.replace(/url\(\s*(['"]?)([^)'"]+)\1\s*\)/gi, (match, quote, rawUrl) => {
        const trimmed = rawUrl.trim();
        if (!trimmed || trimmed.startsWith('data:') || trimmed.startsWith('#') || /^https?:\/\//i.test(trimmed)) {
          return match;
        }
        return `url("${resolveUrl(trimmed, baseHref)}")`;
      });

    // 1. Snapshot live form values into DOM attributes before cloning
    document.querySelectorAll('input').forEach((el) => {
      if (el.type === 'checkbox' || el.type === 'radio') {
        if (el.checked) el.setAttribute('checked', '');
        else el.removeAttribute('checked');
      } else {
        el.setAttribute('value', el.value);
      }
    });
    document.querySelectorAll('textarea').forEach((el) => {
      el.textContent = el.value;
    });
    document.querySelectorAll('select').forEach((el) => {
      Array.from(el.options).forEach((opt) => {
        if (opt.selected) opt.setAttribute('selected', '');
        else opt.removeAttribute('selected');
      });
    });

    // 2. Inline same-origin images so they never 404 when served from Designobo
    const inlineImageCache = new Map();
    const toDataUrl = async (url) => {
      if (inlineImageCache.has(url)) return inlineImageCache.get(url);
      try {
        const res = await fetch(url);
        if (!res.ok) return null;
        const blob = await res.blob();
        const dataUrl = await new Promise((resolve) => {
          const reader = new FileReader();
          reader.onloadend = () => resolve(typeof reader.result === 'string' ? reader.result : null);
          reader.onerror = () => resolve(null);
          reader.readAsDataURL(blob);
        });
        inlineImageCache.set(url, dataUrl);
        return dataUrl;
      } catch {
        return null;
      }
    };

    // 3. Collect all active CSS rules in cascade order
    const collectedCss = [];
    const fallbackStylesheetLinks = [];
    for (const sheet of Array.from(document.styleSheets)) {
      const sheetBase = sheet.href || window.location.href;
      try {
        const rules = Array.from(sheet.cssRules || []).map((r) => r.cssText).join('\n');
        if (rules.trim()) {
          collectedCss.push(rewriteCssUrls(rules, sheetBase));
        }
      } catch {
        // Cross-origin stylesheet (e.g. Google Fonts) — preserve <link>
        if (sheet.href) fallbackStylesheetLinks.push(sheet.href);
      }
    }

    // Also include adoptedStyleSheets if any
    if (Array.isArray(document.adoptedStyleSheets)) {
      for (const sheet of document.adoptedStyleSheets) {
        try {
          const rules = Array.from(sheet.cssRules || []).map((r) => r.cssText).join('\n');
          if (rules.trim()) collectedCss.push(rewriteCssUrls(rules, window.location.href));
        } catch {
          // ignore
        }
      }
    }

    // 4. Clone the live DOM
    const clone = document.documentElement.cloneNode(true);

    // Strip scripts, old stylesheet links, old style tags, and previous designobo meta tags
    clone.querySelectorAll('script, noscript, link[rel="stylesheet"], link[rel="modulepreload"], style, meta[name^="designobo:"]').forEach((n) => n.remove());

    // Inline local <img> sources as data URLs
    const imgs = Array.from(clone.querySelectorAll('img[src]'));
    for (const img of imgs) {
      const rawSrc = img.getAttribute('src');
      if (!rawSrc || rawSrc.startsWith('data:')) continue;
      const abs = resolveUrl(rawSrc, window.location.href);
      if (abs.startsWith(window.location.origin)) {
        const dataUrl = await toDataUrl(abs);
        if (dataUrl) img.setAttribute('src', dataUrl);
      }
    }

    let head = clone.querySelector('head');
    if (!head) {
      head = document.createElement('head');
      clone.insertBefore(head, clone.firstChild);
    }

    if (customTitle) {
      let titleEl = head.querySelector('title');
      if (!titleEl) {
        titleEl = document.createElement('title');
        head.appendChild(titleEl);
      }
      titleEl.textContent = customTitle;
    }

    for (const href of fallbackStylesheetLinks) {
      const link = document.createElement('link');
      link.setAttribute('rel', 'stylesheet');
      link.setAttribute('href', href);
      head.appendChild(link);
    }

    if (collectedCss.length > 0) {
      const styleEl = document.createElement('style');
      styleEl.setAttribute('data-designobo-captured-css', '1:1');
      styleEl.textContent = collectedCss.join('\n\n');
      head.appendChild(styleEl);
    }

    return '<!DOCTYPE html>\n' + clone.outerHTML;
  }, { titleOverride });
}

function injectProvenanceMeta(html, prov, route) {
  const metaBlock = buildMetaTags(prov, route);
  if (!metaBlock) return html;
  if (/<head\b[^>]*>/i.test(html)) {
    return html.replace(/<head\b[^>]*>/i, (match) => `${match}\n${metaBlock}`);
  }
  return `${metaBlock}\n${html}`;
}

async function pushScreen(opts, screenName, route, html, prov) {
  const endpoint = `${opts.push}/api/projects/${encodeURIComponent(opts.project)}/screens/${encodeURIComponent(screenName)}`;
  const headers = {
    'Content-Type': 'text/html; charset=utf-8',
    'X-Designobo-Capture-Mode': prov.captureMode,
  };
  if (opts.token) headers['Authorization'] = `Bearer ${opts.token}`;
  if (prov.repo) headers['X-Designobo-Source-Repo'] = prov.repo;
  if (prov.repoUrl) headers['X-Designobo-Source-Repo-Url'] = prov.repoUrl;
  if (prov.branch) headers['X-Designobo-Source-Branch'] = prov.branch;
  if (prov.commit) headers['X-Designobo-Source-Commit'] = prov.commit;
  if (prov.commitDate) headers['X-Designobo-Source-Commit-Date'] = prov.commitDate;
  if (prov.commitTitle) headers['X-Designobo-Source-Commit-Title'] = prov.commitTitle;
  if (route) headers['X-Designobo-Source-Route'] = route;
  if (prov.dirty) headers['X-Designobo-Source-Dirty'] = 'true';

  const res = await fetch(endpoint, { method: 'PUT', headers, body: html });
  if (!res.ok) {
    const body = await res.text();
    throw new Error(`Push failed (${res.status}) for ${screenName}: ${body}`);
  }
  return res.json();
}

async function main() {
  const opts = parseArgs(process.argv.slice(2));
  const prov = readGitProvenance(opts.repo);
  const playwright = await loadPlaywright(opts.repo);

  console.log(
    `Capturing ${opts.routes.length} screen(s) from ${opts.url} ` +
      `(${prov.repo || 'local'} ${prov.branch || 'detached'}@${(prov.commit || 'none').slice(0, 7)}${prov.dirty ? '+dirty' : ''})`
  );

  if (opts.out) {
    fs.mkdirSync(opts.out, { recursive: true });
  }

  const browser = await playwright.chromium.launch({ headless: true });
  try {
    for (const target of opts.routes) {
      const context = await browser.newContext({
        viewport: target.viewport || opts.viewport,
        colorScheme: target.colorScheme || opts.colorScheme,
      });
      try {
        const page = await context.newPage();
        const fullUrl = new URL(target.route, opts.url).href;
        await page.goto(fullUrl, { waitUntil: 'load', timeout: 30000 });
        await page.waitForLoadState('networkidle', { timeout: 2500 }).catch(() => {});
        if (target.waitFor) {
          await page.locator(target.waitFor).first().waitFor({ state: 'visible', timeout: 10000 });
        }
        if (target.steps?.length) {
          await runSteps(page, target.steps);
        }
        await page.evaluate(() => document.fonts?.ready).catch(() => {});
        if (opts.waitMs > 0) {
          await page.waitForTimeout(opts.waitMs);
        }

        const routeLabel = target.state ? `${target.route} [${target.state}]` : target.route;
        const rawHtml = await capturePageSnapshot(page, target.title || '');
        const html = injectProvenanceMeta(rawHtml, prov, routeLabel);

        if (opts.out) {
          const outPath = path.join(opts.out, target.name);
          fs.writeFileSync(outPath, html, 'utf8');
          console.log(`  ✓ saved ${outPath} (${(html.length / 1024).toFixed(1)} KB)`);
        }

        if (opts.push) {
          await pushScreen(opts, target.name, routeLabel, html, prov);
          console.log(`  ✓ pushed ${target.name} -> ${opts.push}/?project=${opts.project}`);
        }
      } finally {
        await context.close();
      }
    }
  } finally {
    await browser.close();
  }
}

main().catch((err) => {
  console.error(`Error: ${err.message}`);
  process.exit(1);
});
