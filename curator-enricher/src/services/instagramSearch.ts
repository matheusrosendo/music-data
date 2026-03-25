import { searchWithSerper } from "./serper.js";
import { randomDelay } from "../utils/delay.js";

function normalizeNameForComparison(name: string): string {
  return name
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]/g, "");
}

function calculateNameSimilarity(
  curatorName: string,
  instagramUsername: string,
): number {
  const normalizedCurator = normalizeNameForComparison(curatorName);
  const normalizedUsername = normalizeNameForComparison(instagramUsername);

  if (normalizedUsername === normalizedCurator) return 1.0;
  if (normalizedUsername.includes(normalizedCurator)) return 0.8;
  if (normalizedCurator.includes(normalizedUsername)) return 0.7;

  const curatorParts = normalizedCurator.split(/\s+/);
  for (const part of curatorParts) {
    if (part.length > 3 && normalizedUsername.includes(part)) {
      return 0.6;
    }
  }

  return 0;
}

export async function searchInstagramProfile(
  curatorName: string,
): Promise<string | null> {
  try {
    console.log(`   🔍 Searching Instagram for: ${curatorName}`);

    const query = `"${curatorName}" site:instagram.com`;
    const results = await searchWithSerper(query);

    const instagramProfiles: Array<{
      url: string;
      username: string;
      score: number;
    }> = [];

    for (const result of results) {
      const match = result.link.match(/instagram\.com\/([a-zA-Z0-9._]+)\/?$/i);
      if (match) {
        const username = match[1];

        if (
          !/^\d+$/.test(username) &&
          ![
            "accounts",
            "login",
            "explore",
            "direct",
            "stories",
            "reels",
            "p",
            "tv",
            "create",
            "about",
            "support",
            "press",
            "blog",
            "api",
            "privacy",
            "safety",
            "terms",
            "help",
            "developer",
            "policy",
            "legal",
            "copyright",
            "directory",
            "locations",
            "shop",
            "emails",
            "language",
          ].includes(username.toLowerCase())
        ) {
          const score = calculateNameSimilarity(curatorName, username);

          if (score > 0) {
            instagramProfiles.push({
              url: `https://instagram.com/${username}`,
              username,
              score,
            });
          }
        }
      }
    }

    instagramProfiles.sort((a, b) => b.score - a.score);

    if (instagramProfiles.length > 0) {
      const best = instagramProfiles[0];
      console.log(
        `      ✓ Found Instagram: @${best.username} (score: ${best.score.toFixed(2)})`,
      );
      return best.url;
    }

    console.log(`      ℹ No matching Instagram profile found`);
    return null;
  } catch (error: any) {
    console.log(`      ⚠️  Instagram search failed: ${error.message}`);
    return null;
  }
}
