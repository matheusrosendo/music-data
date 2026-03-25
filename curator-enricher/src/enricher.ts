import { Curator, Playlist, EnrichmentResult, InputData } from "./types.js";
import { generateQueries } from "./services/queryGenerator.js";
import { searchWithSerper, filterPriorityLinks } from "./services/serper.js";
import {
  scrapePage,
  shouldScrapeUrl,
  closeBrowser,
} from "./services/scraper.js";
import { searchInstagramProfile } from "./services/instagramSearch.js";
import { randomDelay } from "./utils/delay.js";
import { saveCheckpoint, loadCheckpoint } from "./utils/cache.js";
import { deduplicateContacts } from "./utils/deduplicator.js";
import { calculateConfidence } from "./utils/confidence.js";

interface UniqueCurator {
  id: string;
  displayName: string;
  playlistNames: string[];
}

export async function enrichPlaylists(data: InputData): Promise<InputData> {
  console.log("\n🚀 Starting enrichment process...\n");

  const uniqueCuratorsMap = new Map<string, UniqueCurator>();
  for (const playlist of data.playlists) {
    const curatorId = playlist.curator.id;
    if (!uniqueCuratorsMap.has(curatorId)) {
      uniqueCuratorsMap.set(curatorId, {
        id: curatorId,
        displayName: playlist.curator.displayName,
        playlistNames: [playlist.name],
      });
    } else {
      uniqueCuratorsMap.get(curatorId)!.playlistNames.push(playlist.name);
    }
  }

  const uniqueCurators = Array.from(uniqueCuratorsMap.values());
  console.log(
    `📊 Found ${uniqueCurators.length} unique curators across ${data.playlists.length} playlists\n`,
  );

  const checkpoint = await loadCheckpoint();
  const enrichments: Record<string, EnrichmentResult> =
    checkpoint?.enrichments || {};
  const processedCurators = new Set(checkpoint?.processedCurators || []);

  for (let i = 0; i < uniqueCurators.length; i++) {
    const curator = uniqueCurators[i];

    if (processedCurators.has(curator.id)) {
      console.log(
        `⏭️  [${i + 1}/${uniqueCurators.length}] Skipping ${curator.displayName} (already processed)\n`,
      );
      continue;
    }

    console.log(
      `\n🎯 [${i + 1}/${uniqueCurators.length}] Enriching: ${curator.displayName}`,
    );
    console.log(`   Playlists: ${curator.playlistNames.join(", ")}`);

    const enrichment = await enrichCurator(curator);
    enrichments[curator.id] = enrichment;
    processedCurators.add(curator.id);

    await saveCheckpoint({
      processedCurators: Array.from(processedCurators),
      enrichments,
      timestamp: Date.now(),
    });

    if (i < uniqueCurators.length - 1) {
      await randomDelay();
    }
  }

  await closeBrowser();

  console.log("\n✨ Applying enrichments to playlists...\n");

  for (const playlist of data.playlists) {
    const enrichment = enrichments[playlist.curator.id];
    if (enrichment) {
      Object.assign(playlist.curator, enrichment.contacts);
      playlist.enrichedWith =
        enrichment.contactTypes.length > 0 ? enrichment.contactTypes : [];
    } else {
      playlist.enrichedWith = [];
    }
  }

  console.log("✅ Enrichment complete!\n");

  return data;
}

async function enrichCurator(
  curator: UniqueCurator,
): Promise<EnrichmentResult> {
  const result: EnrichmentResult = {
    curatorId: curator.id,
    contacts: {},
    contactTypes: [],
    confidence: "low",
    sources: [],
  };

  const queries = generateQueries(
    { displayName: curator.displayName },
    curator.playlistNames[0],
  );

  const allLinks: string[] = [];

  for (const query of queries) {
    const searchResults = await searchWithSerper(query);
    const links = filterPriorityLinks(searchResults);
    allLinks.push(...links);

    if (queries.indexOf(query) < queries.length - 1) {
      await randomDelay();
    }
  }

  const uniqueLinks = [...new Set(allLinks)];
  const linksToScrape = uniqueLinks.filter(shouldScrapeUrl).slice(0, 5);

  console.log(
    `   📋 Collected ${uniqueLinks.length} unique links, scraping ${linksToScrape.length}...`,
  );

  for (const link of linksToScrape) {
    const scrapeResult = await scrapePage(link);

    if (scrapeResult.emails.length > 0 && !result.contacts.email) {
      result.contacts.email = scrapeResult.emails[0];
    }

    if (scrapeResult.socialLinks.instagram && !result.contacts.instagram) {
      result.contacts.instagram = scrapeResult.socialLinks.instagram;
    }

    if (scrapeResult.socialLinks.twitter && !result.contacts.twitter) {
      result.contacts.twitter = scrapeResult.socialLinks.twitter;
    }

    if (scrapeResult.socialLinks.youtube && !result.contacts.youtube) {
      result.contacts.youtube = scrapeResult.socialLinks.youtube;
    }

    if (scrapeResult.socialLinks.tiktok && !result.contacts.tiktok) {
      result.contacts.tiktok = scrapeResult.socialLinks.tiktok;
    }

    if (scrapeResult.socialLinks.linktree && !result.contacts.linktree) {
      result.contacts.linktree = scrapeResult.socialLinks.linktree;
    }

    if (scrapeResult.socialLinks.whatsapp && !result.contacts.whatsapp) {
      result.contacts.whatsapp = scrapeResult.socialLinks.whatsapp;
    }

    result.sources.push(link);

    if (linksToScrape.indexOf(link) < linksToScrape.length - 1) {
      await randomDelay();
    }
  }

  if (!result.contacts.instagram) {
    const instagramProfile = await searchInstagramProfile(curator.displayName);
    if (instagramProfile) {
      result.contacts.instagram = instagramProfile;
      result.sources.push("instagram-search");
      await randomDelay();
    }
  }

  result.contacts = deduplicateContacts(
    result.contacts as Record<string, string>,
  );

  result.contactTypes = Object.keys(result.contacts).filter(
    (key) => !["id", "displayName", "profileUrl", "contactHints"].includes(key),
  );

  if (result.contactTypes.length > 0) {
    result.confidence = calculateConfidence(
      curator.displayName,
      curator.playlistNames[0],
      result.sources.join(" "),
    );
  }

  console.log(
    `   ✓ Found: ${result.contactTypes.join(", ") || "nothing"} (${result.confidence})`,
  );

  return result;
}
