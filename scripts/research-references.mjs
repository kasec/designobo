#!/usr/bin/env node
/**
 * Designobo Free-First External Reference Researcher & Visual Capture CLI
 *
 * Zero-API-key toolkit for creative discovery interviews (Web/UI, Transitions,
 * Logos, Game Characters/Sprites, Video Demo Animations):
 *
 *   reddit   Search Reddit's public JSON endpoints for real community showcases
 *   x        Fetch public oEmbed + syndication metadata/media for discovered X/Twitter URLs
 *   inspect  Extract OpenGraph / Twitter card / favicon / theme metadata from web pages
 *   capture  Capture a web page screenshot (via Playwright or local Chromium) or download a
 *            direct reference image, and optionally upload it to a Designobo project asset store
 *   upload   Upload any local media/doc file straight to Designobo (/api/projects/:id/assets/:name)
 *
 * Examples:
 *   node scripts/research-references.mjs reddit \
 *     --query "pixel art rpg sprites" --subreddits "PixelArt,gamedev" --limit 8
 *
 *   node scripts/research-references.mjs x \
 *     --url "https://x.com/emilkowalski_/status/1234567890"
 *
 *   node scripts/research-references.mjs inspect \
 *     --url "https://godly.website" --url "https://lospec.com/palette-list"
 *
 *   node scripts/research-references.mjs capture \
 *     --url "https://godly.website" --name "ref-godly.png" \
 *     --out ./tmp/refs --push http://localhost:8080 --project my-discovery
 *
 *   node scripts/research-references.mjs capture \
 *     --image-url "https://i.redd.it/example.png" --name "ref-sprite-01.png" \
 *     --push http://localhost:8080 --project my-discovery
 *
 *   node scripts/research-references.mjs upload \
 *     --file ./creative-brief.md --name creative-brief.md \
 *     --push http://localhost:8080 --project my-discovery
 */

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';

const USER_AGENT =
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36';
const REDDIT_USER_AGENT = 'macos:designobo.reference-cli:v1.0.0 (by /u/designobo)';

function printUsage() {
  console.log(`Designobo Free-First Reference Researcher & Visual Capture CLI

Usage:
  node scripts/research-references.mjs <command> [options]

Commands:
  reddit    Search Reddit (or inspect discovered Reddit post URLs via official oEmbed)
            --query <text>             Search query (tries public JSON; returns search_web fallback if auth-gated)
            --url <reddit-post-url>    Inspect a discovered Reddit post URL via official oEmbed (repeatable)
            --subreddits <a,b,c>       Optional comma-separated subreddit list
            --sort <relevance|top|hot|new> (default: top)
            --time <all|year|month|week>   (default: year)
            --limit <n>                Max results (default: 10, max: 25)

  x         Inspect discovered X/Twitter status URLs via public oEmbed & syndication
            --url <tweet-url>          Tweet URL (repeatable)

  inspect   Fetch page OpenGraph / Twitter meta tags & preview image URLs
            --url <page-url>           Page URL (repeatable)

  capture   Screenshot a web page (Playwright or cached Chromium) or fetch a direct image
            --url <page-url>           Web page URL to screenshot
            --image-url <img-url>      Direct image URL to download instead of screenshotting
            --name <filename>          Output filename (e.g. ref-01.png)
            --out <dir>                Local directory to save captured file
            --push <designobo-url>     Upload to Designobo (PUT /api/projects/:id/assets/:name)
            --project <id>             Target Designobo project ID (required with --push)
            --token <bearer>           Optional Bearer token (defaults to $DESIGNOBO_API_TOKEN)
            --viewport <WxH>           Viewport size for page capture (default: 1280x800)
            --wait-ms <ms>             Extra settle delay in ms (default: 1200)

  upload    Upload an existing local file to Designobo's project asset store
            --file <path>              Local file path (required)
            --name <filename>          Asset filename in Designobo (defaults to basename)
            --push <designobo-url>     Designobo server URL (required)
            --project <id>             Target Designobo project ID (required)
            --token <bearer>           Optional Bearer token (defaults to $DESIGNOBO_API_TOKEN)
`);
}

function parseFlags(argv) {
  const flags = { urls: [] };
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    const next = () => {
      if (i + 1 >= argv.length) throw new Error(`Missing value for ${arg}`);
      return argv[++i];
    };
    switch (arg) {
      case '-h':
      case '--help':
        flags.help = true;
        break;
      case '--query':
        flags.query = next();
        break;
      case '--subreddits':
        flags.subreddits = next();
        break;
      case '--sort':
        flags.sort = next();
        break;
      case '--time':
        flags.time = next();
        break;
      case '--limit':
        flags.limit = Math.min(Math.max(parseInt(next(), 10) || 10, 1), 25);
        break;
      case '--url':
        flags.urls.push(next());
        break;
      case '--image-url':
        flags.imageUrl = next();
        break;
      case '--name':
        flags.name = next();
        break;
      case '--file':
        flags.file = path.resolve(next());
        break;
      case '--out':
        flags.out = path.resolve(next());
        break;
      case '--push':
        flags.push = next().replace(/\/+$/, '');
        break;
      case '--project':
        flags.project = next();
        break;
      case '--token':
        flags.token = next();
        break;
      case '--viewport': {
        const [w, h] = next().toLowerCase().split('x').map(Number);
        if (!w || !h) throw new Error('Invalid --viewport format; expected WxH (e.g. 1280x800)');
        flags.viewport = { width: w, height: h };
        break;
      }
      case '--wait-ms':
        flags.waitMs = Math.max(0, parseInt(next(), 10) || 0);
        break;
      default:
        throw new Error(`Unknown option: ${arg}`);
    }
  }
  flags.token = flags.token || process.env.DESIGNOBO_API_TOKEN || '';
  flags.viewport = flags.viewport || { width: 1280, height: 800 };
  flags.waitMs = flags.waitMs ?? 1200;
  return flags;
}

function decodeHtmlEntities(str = '') {
  return String(str)
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&#x27;/g, "'")
    .replace(/&#x2F;/g, '/');
}

function looksBlocked(status, body) {
  if (status === 403 || status === 429 || status === 503) {
    const lc = (body || '').toLowerCase();
    if (
      lc.includes('cloudflare') ||
      lc.includes('cf-chl') ||
      lc.includes('captcha') ||
      lc.includes('verify you are human') ||
      lc.includes('attention required')
    ) {
      return true;
    }
  }
  return false;
}

function extractRedditImage(post) {
  if (!post) return '';
  if (post.url_overridden_by_dest && /\.(png|jpe?g|webp|gif)(\?.*)?$/i.test(post.url_overridden_by_dest)) {
    return post.url_overridden_by_dest;
  }
  const previewSrc = post.preview?.images?.[0]?.source?.url;
  if (previewSrc) return decodeHtmlEntities(previewSrc);

  if (post.is_gallery && post.media_metadata) {
    const firstKey = Object.keys(post.media_metadata)[0];
    const meta = firstKey && post.media_metadata[firstKey];
    const u = meta?.s?.u || meta?.s?.gif;
    if (u) return decodeHtmlEntities(u);
  }
  if (post.thumbnail && /^https?:\/\//.test(post.thumbnail)) {
    return decodeHtmlEntities(post.thumbnail);
  }
  return '';
}

async function fetchRedditOembed(postUrl) {
  try {
    const endpoint = `https://www.reddit.com/oembed?url=${encodeURIComponent(postUrl)}`;
    const res = await fetch(endpoint, {
      headers: { 'User-Agent': REDDIT_USER_AGENT, Accept: 'application/json' },
      signal: AbortSignal.timeout(12000),
    });
    if (!res.ok) {
      return { source: 'reddit', url: postUrl, status: res.status, error: `oEmbed returned HTTP ${res.status}` };
    }
    const data = await res.json();
    return {
      source: 'reddit',
      url: postUrl,
      title: data.title || '',
      author: data.author_name || '',
      provider: data.provider_name || 'reddit',
      oembedHtml: data.html || '',
    };
  } catch (err) {
    return { source: 'reddit', url: postUrl, error: err.message };
  }
}

async function cmdReddit(flags) {
  if (flags.urls.length > 0 && !flags.query) {
    const results = [];
    for (const u of flags.urls) {
      results.push(await fetchRedditOembed(u));
    }
    console.log(JSON.stringify({ mode: 'oembed', count: results.length, results }, null, 2));
    return;
  }

  if (!flags.query) {
    throw new Error('reddit requires --query <text> or --url <reddit-post-url>');
  }
  const limit = flags.limit || 10;
  const sort = flags.sort || 'top';
  const time = flags.time || 'year';
  const subs = (flags.subreddits || '')
    .split(',')
    .map((s) => s.trim().replace(/^r\//i, ''))
    .filter(Boolean);

  const searchWebQueries =
    subs.length > 0
      ? subs.map((s) => `site:reddit.com/r/${s} ${flags.query}`)
      : [`site:reddit.com ${flags.query}`];

  const endpoints = [];
  if (subs.length > 0) {
    const multi = subs.join('+');
    endpoints.push(
      `https://www.reddit.com/r/${encodeURIComponent(multi)}/search.json?q=${encodeURIComponent(
        flags.query
      )}&restrict_sr=1&sort=${encodeURIComponent(sort)}&t=${encodeURIComponent(time)}&limit=${limit}&raw_json=1`
    );
  } else {
    endpoints.push(
      `https://www.reddit.com/search.json?q=${encodeURIComponent(
        flags.query
      )}&sort=${encodeURIComponent(sort)}&t=${encodeURIComponent(time)}&limit=${limit}&raw_json=1`
    );
  }

  const results = [];
  const errors = [];
  let authRequired = false;

  for (const endpoint of endpoints) {
    try {
      const res = await fetch(endpoint, {
        headers: {
          'User-Agent': REDDIT_USER_AGENT,
          Accept: 'application/json',
        },
        redirect: 'manual',
        signal: AbortSignal.timeout(15000),
      });
      if (res.status >= 300 && res.status < 400) {
        const loc = res.headers.get('location') || '';
        const isLogin = loc.includes('/login');
        if (isLogin) authRequired = true;
        errors.push({ endpoint, status: res.status, authRequired: isLogin, location: loc });
        continue;
      }
      if (!res.ok) {
        const text = await res.text();
        if (res.status === 401 || res.status === 403 || res.status === 429) {
          authRequired = true;
        }
        errors.push({ endpoint, status: res.status, authRequired, blocked: looksBlocked(res.status, text) });
        continue;
      }
      const data = await res.json();
      const children = data?.data?.children || [];
      for (const child of children) {
        const p = child?.data;
        if (!p || p.over_18) continue;
        results.push({
          source: 'reddit',
          subreddit: p.subreddit_name_prefixed || `r/${p.subreddit}`,
          title: p.title || '',
          author: p.author || '',
          score: p.score || 0,
          comments: p.num_comments || 0,
          permalink: p.permalink ? `https://www.reddit.com${p.permalink}` : '',
          externalUrl: p.url_overridden_by_dest || p.url || '',
          imageUrl: extractRedditImage(p),
          flair: p.link_flair_text || '',
          createdAt: p.created_utc ? new Date(p.created_utc * 1000).toISOString() : '',
        });
      }
    } catch (err) {
      errors.push({ endpoint, error: err.message });
    }
  }

  // Prefer posts with visual media first, then by score
  results.sort((a, b) => {
    const aHasImg = a.imageUrl ? 1 : 0;
    const bHasImg = b.imageUrl ? 1 : 0;
    if (aHasImg !== bHasImg) return bHasImg - aHasImg;
    return b.score - a.score;
  });

  console.log(
    JSON.stringify(
      {
        query: flags.query,
        subreddits: subs,
        count: results.length,
        authRequired,
        fallbackHint: authRequired
          ? 'Reddit gated direct JSON search from this IP; run the suggested searchWebQueries with your agent web search tool, then inspect/capture the discovered URLs.'
          : undefined,
        searchWebQueries,
        results,
        errors,
      },
      null,
      2
    )
  );
}

function parseTweetId(rawUrl) {
  const m = String(rawUrl || '').match(/(?:twitter\.com|x\.com)\/[^/]+\/status(?:es)?\/(\d+)/i);
  return m ? m[1] : '';
}

function computeSyndicationToken(id) {
  return ((Number(id) / 1e15) * Math.PI).toString(36).replace(/(0+|\.)/g, '');
}

async function fetchTweet(rawUrl) {
  const id = parseTweetId(rawUrl);
  const out = {
    source: 'x',
    url: rawUrl,
    tweetId: id,
    author: '',
    handle: '',
    text: '',
    mediaUrls: [],
    oembedHtml: '',
    note: '',
  };

  // 1. Public Twitter oEmbed
  try {
    const oembedUrl = `https://publish.twitter.com/oembed?omit_script=true&dnt=true&url=${encodeURIComponent(rawUrl)}`;
    const res = await fetch(oembedUrl, {
      headers: { 'User-Agent': USER_AGENT, Accept: 'application/json' },
      signal: AbortSignal.timeout(12000),
    });
    if (res.ok) {
      const data = await res.json();
      out.author = data.author_name || '';
      if (data.author_url) {
        const hm = data.author_url.match(/(?:twitter\.com|x\.com)\/([^/?#]+)/i);
        if (hm) out.handle = `@${hm[1]}`;
      }
      out.oembedHtml = data.html || '';
      const pMatch = (data.html || '').match(/<p[^>]*>([\s\S]*?)<\/p>/i);
      if (pMatch) {
        out.text = decodeHtmlEntities(pMatch[1].replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim());
      }
    }
  } catch {
    // continue to syndication
  }

  // 2. Public embed syndication endpoint for media thumbnails
  if (id) {
    try {
      const token = computeSyndicationToken(id);
      const synUrl = `https://cdn.syndication.twimg.com/tweet-result?id=${encodeURIComponent(id)}&lang=en&token=${encodeURIComponent(token)}`;
      const res = await fetch(synUrl, {
        headers: { 'User-Agent': USER_AGENT, Accept: 'application/json' },
        signal: AbortSignal.timeout(12000),
      });
      if (res.ok) {
        const data = await res.json();
        if (data.text && !out.text) out.text = data.text;
        if (data.user?.name && !out.author) out.author = data.user.name;
        if (data.user?.screen_name && !out.handle) out.handle = `@${data.user.screen_name}`;
        const media = [];
        for (const p of data.photos || []) {
          if (p.url) media.push(p.url);
        }
        for (const m of data.mediaDetails || []) {
          if (m.media_url_https && !media.includes(m.media_url_https)) {
            media.push(m.media_url_https);
          }
        }
        if (data.video?.poster && !media.includes(data.video.poster)) {
          media.push(data.video.poster);
        }
        out.mediaUrls = media;
      }
    } catch {
      // keep whatever oEmbed returned
    }
  }

  if (!out.text && out.mediaUrls.length === 0) {
    out.note = 'Tweet metadata unavailable without auth or protected/deleted; open link directly or configure an optional X/Exa/Apify connector.';
  }
  return out;
}

async function cmdX(flags) {
  if (flags.urls.length === 0) {
    throw new Error('x requires at least one --url <tweet-url>');
  }
  const results = [];
  for (const u of flags.urls) {
    results.push(await fetchTweet(u));
  }
  console.log(JSON.stringify({ count: results.length, results }, null, 2));
}

function extractMeta(html, baseUrl) {
  const getMeta = (keys) => {
    for (const key of keys) {
      const re1 = new RegExp(`<meta[^>]+(?:property|name)=["']${key}["'][^>]+content=["']([^"']+)["']`, 'i');
      const re2 = new RegExp(`<meta[^>]+content=["']([^"']+)["'][^>]+(?:property|name)=["']${key}["']`, 'i');
      const m = html.match(re1) || html.match(re2);
      if (m && m[1]) return decodeHtmlEntities(m[1].trim());
    }
    return '';
  };

  const titleMatch = html.match(/<title[^>]*>([\s\S]*?)<\/title>/i);
  const title = getMeta(['og:title', 'twitter:title']) || (titleMatch ? decodeHtmlEntities(titleMatch[1].replace(/\s+/g, ' ').trim()) : '');
  const description = getMeta(['og:description', 'twitter:description', 'description']);
  const siteName = getMeta(['og:site_name']);
  const themeColor = getMeta(['theme-color']);
  const rawImg = getMeta(['og:image:secure_url', 'og:image', 'twitter:image:src', 'twitter:image']);
  const canonicalMatch = html.match(/<link[^>]+rel=["']canonical["'][^>]+href=["']([^"']+)["']/i);
  const iconMatch = html.match(/<link[^>]+rel=["'](?:shortcut )?icon["'][^>]+href=["']([^"']+)["']/i);

  const absolutize = (maybeRel) => {
    if (!maybeRel) return '';
    try {
      return new URL(maybeRel, baseUrl).href;
    } catch {
      return maybeRel;
    }
  };

  return {
    title,
    description,
    siteName,
    themeColor,
    imageUrl: absolutize(rawImg),
    canonicalUrl: absolutize(canonicalMatch?.[1] || baseUrl),
    iconUrl: absolutize(iconMatch?.[1] || ''),
  };
}

async function cmdInspect(flags) {
  if (flags.urls.length === 0) {
    throw new Error('inspect requires at least one --url <page-url>');
  }
  const results = [];
  for (const rawUrl of flags.urls) {
    try {
      const res = await fetch(rawUrl, {
        headers: {
          'User-Agent': USER_AGENT,
          Accept: 'text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8',
          'Accept-Language': 'en-US,en;q=0.9',
        },
        redirect: 'follow',
        signal: AbortSignal.timeout(15000),
      });
      const body = await res.text();
      const blocked = looksBlocked(res.status, body);
      const meta = extractMeta(body, res.url || rawUrl);
      results.push({
        url: rawUrl,
        finalUrl: res.url || rawUrl,
        status: res.status,
        blocked,
        ...meta,
      });
    } catch (err) {
      results.push({ url: rawUrl, error: err.message });
    }
  }
  console.log(JSON.stringify({ count: results.length, results }, null, 2));
}

async function tryLoadPlaywright() {
  const candidates = [];
  if (process.env.PLAYWRIGHT_PATH) candidates.push(process.env.PLAYWRIGHT_PATH);
  for (const dir of [process.cwd(), path.dirname(new URL(import.meta.url).pathname)]) {
    for (const pkg of ['playwright', 'playwright-core', '@playwright/test']) {
      const p = path.join(dir, 'node_modules', pkg);
      if (fs.existsSync(p)) candidates.push(p);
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
        // continue
      }
    }
  }
  try {
    const mod = await import('playwright');
    if (mod?.chromium || mod?.default?.chromium) return mod.chromium ? mod : mod.default;
  } catch {
    // not installed globally
  }
  return null;
}

function findLocalChromiumBinary() {
  const envBin = process.env.CHROMIUM_BIN || process.env.CHROME_BIN;
  if (envBin && fs.existsSync(envBin)) return envBin;

  const cacheDirs = [
    path.join(os.homedir(), 'Library', 'Caches', 'ms-playwright'),
    path.join(os.homedir(), '.cache', 'ms-playwright'),
  ];

  const found = [];
  for (const cacheDir of cacheDirs) {
    if (!fs.existsSync(cacheDir)) continue;
    let entries = [];
    try {
      entries = fs.readdirSync(cacheDir);
    } catch {
      continue;
    }
    // Prefer newer revisions first
    entries.sort().reverse();
    for (const entry of entries) {
      if (!entry.startsWith('chromium')) continue;
      const base = path.join(cacheDir, entry);
      const subPaths = [
        'chrome-mac-arm64/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing',
        'chrome-mac/Chromium.app/Contents/MacOS/Chromium',
        'chrome-headless-shell-mac-arm64/chrome-headless-shell',
        'chrome-headless-shell-mac-x64/chrome-headless-shell',
        'chrome-linux/chrome',
        'chrome-headless-shell-linux64/chrome-headless-shell',
      ];
      for (const rel of subPaths) {
        const full = path.join(base, rel);
        if (fs.existsSync(full)) found.push(full);
      }
    }
  }
  if (found.length > 0) return found[0];

  const systemCandidates = [
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
    '/Applications/Chromium.app/Contents/MacOS/Chromium',
    '/Applications/Brave Browser.app/Contents/MacOS/Brave Browser',
    '/usr/bin/google-chrome',
    '/usr/bin/chromium',
    '/usr/bin/chromium-browser',
  ];
  for (const c of systemCandidates) {
    if (fs.existsSync(c)) return c;
  }
  return '';
}

async function capturePageScreenshot(targetUrl, outPath, viewport, waitMs) {
  const pw = await tryLoadPlaywright();
  if (pw) {
    const browser = await pw.chromium.launch({ headless: true });
    try {
      const context = await browser.newContext({ viewport, userAgent: USER_AGENT });
      const page = await context.newPage();
      await page.goto(targetUrl, { waitUntil: 'domcontentloaded', timeout: 25000 });
      try {
        await page.waitForLoadState('networkidle', { timeout: 6000 });
      } catch {
        // Proceed after domcontentloaded + settle delay
      }
      if (waitMs > 0) await page.waitForTimeout(waitMs);
      await page.screenshot({ path: outPath, fullPage: false });
      return { engine: 'playwright' };
    } finally {
      await browser.close();
    }
  }

  const bin = findLocalChromiumBinary();
  if (!bin) {
    throw new Error(
      'No Playwright package or local Chromium/Chrome binary found. Set CHROMIUM_BIN or install Playwright.'
    );
  }

  const args = [
    '--headless=new',
    '--disable-gpu',
    '--hide-scrollbars',
    '--no-first-run',
    '--no-default-browser-check',
    `--window-size=${viewport.width},${viewport.height}`,
    `--virtual-time-budget=${Math.max(2000, waitMs + 1500)}`,
    `--screenshot=${outPath}`,
    targetUrl,
  ];
  // chrome-headless-shell uses --headless instead of --headless=new
  if (path.basename(bin).includes('headless-shell')) {
    args[0] = '--headless';
  }

  execFileSync(bin, args, { stdio: 'ignore', timeout: 30000 });
  if (!fs.existsSync(outPath) || fs.statSync(outPath).size === 0) {
    throw new Error(`Chromium screenshot produced no output at ${outPath}`);
  }
  return { engine: `chromium-cli (${path.basename(bin)})` };
}

function guessExtFromContentType(ct = '', fallback = '.png') {
  const lc = ct.toLowerCase();
  if (lc.includes('image/png')) return '.png';
  if (lc.includes('image/jpeg') || lc.includes('image/jpg')) return '.jpg';
  if (lc.includes('image/webp')) return '.webp';
  if (lc.includes('image/gif')) return '.gif';
  if (lc.includes('image/svg+xml')) return '.svg';
  if (lc.includes('image/avif')) return '.avif';
  return fallback;
}

async function uploadToDesignobo(buffer, filename, pushBase, projectId, token) {
  const url = `${pushBase}/api/projects/${encodeURIComponent(projectId)}/assets/${encodeURIComponent(filename)}`;
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(url, {
    method: 'PUT',
    headers,
    body: buffer,
    signal: AbortSignal.timeout(20000),
  });
  if (!res.ok) {
    const errText = await res.text();
    throw new Error(`Designobo asset upload failed (${res.status}): ${errText}`);
  }
  return await res.json();
}

async function cmdCapture(flags) {
  const targetUrl = flags.urls[0] || '';
  const imageUrl = flags.imageUrl || '';
  if (!targetUrl && !imageUrl) {
    throw new Error('capture requires either --url <page-url> or --image-url <img-url>');
  }
  if (flags.push && !flags.project) {
    throw new Error('--project <id> is required when using --push');
  }

  let outName = flags.name || '';
  let buffer;
  let engine = '';

  if (imageUrl) {
    const res = await fetch(imageUrl, {
      headers: { 'User-Agent': USER_AGENT, Accept: 'image/*,*/*;q=0.8' },
      redirect: 'follow',
      signal: AbortSignal.timeout(20000),
    });
    if (!res.ok) {
      throw new Error(`Failed to fetch image (${res.status}) from ${imageUrl}`);
    }
    const arr = await res.arrayBuffer();
    buffer = Buffer.from(arr);
    const ct = res.headers.get('content-type') || '';
    const ext = guessExtFromContentType(ct, path.extname(new URL(imageUrl).pathname) || '.png');
    if (!outName) {
      outName = `ref-${Date.now()}${ext}`;
    } else if (!path.extname(outName)) {
      outName += ext;
    }
    engine = 'direct-image-fetch';
  } else {
    if (!outName) {
      const slug = targetUrl
        .replace(/^https?:\/\//i, '')
        .replace(/[^a-zA-Z0-9_-]+/g, '-')
        .replace(/^-+|-+$/g, '')
        .slice(0, 40);
      outName = `ref-${slug || Date.now()}.png`;
    } else if (!path.extname(outName)) {
      outName += '.png';
    }
    const tmpDir = flags.out || fs.mkdtempSync(path.join(os.tmpdir(), 'designobo-ref-'));
    fs.mkdirSync(tmpDir, { recursive: true });
    const tmpPath = path.join(tmpDir, outName);
    const cap = await capturePageScreenshot(targetUrl, tmpPath, flags.viewport, flags.waitMs);
    engine = cap.engine;
    buffer = fs.readFileSync(tmpPath);
    if (!flags.out) {
      fs.rmSync(tmpDir, { recursive: true, force: true });
    }
  }

  let savedLocalPath = '';
  if (flags.out) {
    fs.mkdirSync(flags.out, { recursive: true });
    savedLocalPath = path.join(flags.out, outName);
    fs.writeFileSync(savedLocalPath, buffer);
  }

  let uploaded = null;
  if (flags.push) {
    uploaded = await uploadToDesignobo(buffer, outName, flags.push, flags.project, flags.token);
  }

  console.log(
    JSON.stringify(
      {
        ok: true,
        name: outName,
        sizeBytes: buffer.length,
        engine,
        sourceUrl: imageUrl || targetUrl,
        localPath: savedLocalPath || undefined,
        designoboAsset: uploaded || undefined,
      },
      null,
      2
    )
  );
}

async function cmdUpload(flags) {
  if (!flags.file) throw new Error('upload requires --file <path>');
  if (!flags.push) throw new Error('upload requires --push <designobo-url>');
  if (!flags.project) throw new Error('upload requires --project <id>');

  const buffer = fs.readFileSync(flags.file);
  const name = flags.name || path.basename(flags.file);
  const uploaded = await uploadToDesignobo(buffer, name, flags.push, flags.project, flags.token);
  console.log(JSON.stringify({ ok: true, file: flags.file, designoboAsset: uploaded }, null, 2));
}

async function main() {
  const [command, ...rest] = process.argv.slice(2);
  if (!command || command === '-h' || command === '--help') {
    printUsage();
    process.exit(0);
  }
  const flags = parseFlags(rest);
  if (flags.help) {
    printUsage();
    process.exit(0);
  }

  switch (command) {
    case 'reddit':
      await cmdReddit(flags);
      break;
    case 'x':
      await cmdX(flags);
      break;
    case 'inspect':
      await cmdInspect(flags);
      break;
    case 'capture':
      await cmdCapture(flags);
      break;
    case 'upload':
      await cmdUpload(flags);
      break;
    default:
      throw new Error(`Unknown command: ${command}`);
  }
}

main().catch((err) => {
  console.error(JSON.stringify({ ok: false, error: err.message }));
  process.exit(1);
});
