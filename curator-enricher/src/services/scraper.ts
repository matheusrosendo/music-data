import { chromium, Browser, Page } from "playwright";
import { load } from "cheerio";
import { ScraperResult } from "../types.js";
import {
  EMAIL_REGEX,
  SOCIAL_PATTERNS,
  USER_AGENTS,
  INVALID_INSTAGRAM_PATHS,
} from "../constants.js";
import { config } from "../config.js";

let browser: Browser | null = null;

async function getBrowser(): Promise<Browser> {
  if (!browser) {
    browser = await chromium.launch({ headless: true });
  }
  return browser;
}

export async function closeBrowser(): Promise<void> {
  if (browser) {
    await browser.close();
    browser = null;
  }
}

function randomUserAgent(): string {
  return USER_AGENTS[Math.floor(Math.random() * USER_AGENTS.length)];
}

export async function scrapePage(url: string): Promise<ScraperResult> {
  const result: ScraperResult = {
    url,
    emails: [],
    socialLinks: {},
  };

  try {
    console.log(`   🌐 Scraping: ${url}`);

    const browser = await getBrowser();
    const page = await browser.newPage({
      userAgent: randomUserAgent(),
    });

    await page.setViewportSize({ width: 1280, height: 720 });

    await page.goto(url, {
      waitUntil: "domcontentloaded",
      timeout: config.requestTimeoutMs,
    });

    await page.waitForTimeout(2000);

    const content = await page.content();
    const text = (await page.textContent("body")) || "";

    await page.close();

    const $ = load(content);

    const emails = content.match(EMAIL_REGEX) || [];
    result.emails = [...new Set(emails)];

    $("a[href]").each((_, element) => {
      const href = $(element).attr("href");
      if (!href) return;

      if (
        SOCIAL_PATTERNS.instagram.test(href) &&
        !result.socialLinks.instagram
      ) {
        const match = href.match(SOCIAL_PATTERNS.instagram);
        const username = match?.[1];
        if (
          username &&
          !INVALID_INSTAGRAM_PATHS.includes(username.toLowerCase()) &&
          !/^\d+$/.test(username)
        ) {
          result.socialLinks.instagram = `https://instagram.com/${username}`;
        }
      }

      if (SOCIAL_PATTERNS.twitter.test(href) && !result.socialLinks.twitter) {
        const match = href.match(SOCIAL_PATTERNS.twitter);
        if (match)
          result.socialLinks.twitter = `https://twitter.com/${match[1]}`;
      }

      if (SOCIAL_PATTERNS.youtube.test(href) && !result.socialLinks.youtube) {
        const match = href.match(SOCIAL_PATTERNS.youtube);
        if (match)
          result.socialLinks.youtube = `https://youtube.com/${match[1]}`;
      }

      if (SOCIAL_PATTERNS.tiktok.test(href) && !result.socialLinks.tiktok) {
        const match = href.match(SOCIAL_PATTERNS.tiktok);
        if (match)
          result.socialLinks.tiktok = `https://tiktok.com/@${match[1]}`;
      }

      if (SOCIAL_PATTERNS.linktree.test(href) && !result.socialLinks.linktree) {
        const match = href.match(SOCIAL_PATTERNS.linktree);
        if (match)
          result.socialLinks.linktree = `https://linktr.ee/${match[1]}`;
      }

      if (SOCIAL_PATTERNS.whatsapp.test(href) && !result.socialLinks.whatsapp) {
        const match = href.match(SOCIAL_PATTERNS.whatsapp);
        if (match) result.socialLinks.whatsapp = `https://wa.me/${match[1]}`;
      }
    });

    result.text = text.substring(0, 500);

    console.log(
      `      ✓ Emails: ${result.emails.length}, Social: ${Object.keys(result.socialLinks).length}`,
    );
  } catch (error: any) {
    console.log(`      ⚠️  Scrape failed: ${error.message}`);
  }

  return result;
}

export function shouldScrapeUrl(url: string): boolean {
  const urlLower = url.toLowerCase();

  if (
    urlLower.includes("/p/") ||
    urlLower.includes("/reel/") ||
    urlLower.includes("/reels/")
  ) {
    return false;
  }

  const scrapablePatterns = [
    "instagram.com",
    "linktr.ee",
    "twitter.com",
    "x.com",
  ];

  return scrapablePatterns.some((pattern) => urlLower.includes(pattern));
}
