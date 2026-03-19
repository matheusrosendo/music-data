# Curator Enrichment Worker (Node.js + Playwright)

## 🎯 Goal

Build a CLI tool that enriches Spotify playlist curators with possible contact information (Instagram, email, WhatsApp, Linktree, etc.) based on an input JSON file.

The tool must be **slow, safe, and non-aggressive**. It can take hours or days to complete.
Use typescript and node.

---

## 📥 Input

A JSON file containing playlists in the following format:

```json
{
  "id": "0ovhyZHUmpV3dDJrPXyrA2",
  "name": "Indie Folk Brasil",
  "description": "Nova MPB, Indie Nacional, Folk Nacional, Folk Rock",
  "followerCount": 526,
  "trackCount": 0,
  "lastUpdated": "",
  "spotifyUrl": "https://open.spotify.com/playlist/0ovhyZHUmpV3dDJrPXyrA2",
  "curator": {
    "id": "0mz1mi6t7gtmimnyx1ybcnv5n",
    "displayName": "Murilo",
    "profileUrl": "https://open.spotify.com/user/0mz1mi6t7gtmimnyx1ybcnv5n",
    "contactHints": []
  },
  "sampleTracks": []
}
```

---

## 📤 Output

Generate a new JSON file with:

- Same structure
- Empty fields removed (e.g. `trackCount: 0`, `lastUpdated: ""`, empty arrays)
- Enriched curator object with contact data
- Include a field for enriched objects: enrichedWith: ["serper", "instagram", "linktree", ...]

Example:

```json
{
  "id": "0ovhyZHUmpV3dDJrPXyrA2",
  "name": "Indie Folk Brasil",
  "description": "Nova MPB, Indie Nacional, Folk Nacional, Folk Rock",
  "followerCount": 526,
  "spotifyUrl": "https://open.spotify.com/playlist/0ovhyZHUmpV3dDJrPXyrA2",
  "curator": {
    "id": "0mz1mi6t7gtmimnyx1ybcnv5n",
    "displayName": "Murilo",
    "profileUrl": "https://open.spotify.com/user/0mz1mi6t7gtmimnyx1ybcnv5n",
    "instagram": "https://instagram.com/murilospotify",
    "email": "murilospotify@gmail.com"
  }
}
```

---

## ▶️ Usage

```bash
node run dev input.json
```

The script should automatically generate:

```
input.enriched.json
```

---

## ⚙️ Environment Configuration (.env)

All configuration must come from a `.env` file:

```env
SERPER_API_KEY=your_key_here
MAX_CONCURRENCY=1
MIN_DELAY_MS=5000
MAX_DELAY_MS=20000
REQUEST_TIMEOUT_MS=30000
RETRY_MAX=5
RETRY_BASE_DELAY_MS=5000
```

---

## 🔍 Enrichment Strategy

### 1. Generate Search Queries

For each curator:

- "{name} spotify"
- "{name} playlist spotify"
- "{name} instagram"
- "{name} music"
- "{playlist name} spotify"

---

### 2. Use Google Search API (Serper)

- Send queries
- Extract result links

Prioritize domains:

- instagram.com
- linktr.ee
- twitter.com
- youtube.com
- medium.com
- personal websites
- email addresses

---

### 3. Use Playwright (only when needed)

Open pages to extract:

- emails
- social links
- bio content

Targets:

- Instagram profiles
- Linktree pages
- personal websites

---

## 🧠 Anti-bot Strategy (CRITICAL)

The script MUST:

- Use random delays (5–20 seconds)
- Use 1–2 concurrent workers max
- Rotate user agents
- Retry with exponential backoff
- Cache processed queries
- Avoid hitting same domain repeatedly

This tool must behave like a human, not a bot.

---

## 🧩 Heuristics

Assign confidence scores:

- Exact name + playlist match → high
- Username similarity → medium
- Generic name → low

---

## 🛠️ Tech Stack

- Node.js (LTS)
- TypeScript
- Playwright
- Axios / Fetch
- Cheerio
- dotenv

---

## 📦 Features

- CLI logs (progress)
- Resume capability (skip processed entries)
- Checkpoint saving
- Deduplication of contacts

---

## ⚠️ Constraints

- Do NOT scrape aggressively
- Prefer Google over direct scraping
- Avoid triggering CAPTCHA
- Accuracy is less important than safety

---

## 💡 Mindset

This is a **data enrichment pipeline**, not a brute-force scraper.

Safety, stability, and long execution time are expected.
