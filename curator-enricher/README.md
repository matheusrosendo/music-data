# Curator Enricher

A CLI tool that enriches Spotify playlist curators with contact information using Google Search (Serper API) and Playwright scraping.

## Features

- 🔍 **Smart Search**: Uses Google Search API (Serper) to find curator contact information
- 🌐 **Web Scraping**: Playwright-based scraping for Instagram, Linktree, Twitter, etc.
- 🤖 **Anti-Bot Protection**: Random delays, user agent rotation, exponential backoff
- 💾 **Resume Capability**: Checkpoint system to resume after interruption
- 🧹 **Clean Output**: Removes empty fields, deduplicates contacts
- 📊 **Progress Tracking**: Console logs with detailed progress

## Setup

### 1. Install Dependencies

```bash
npm install
```

### 2. Install Playwright Browsers

```bash
npx playwright install chromium
```

### 3. Configure Environment

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

Edit `.env` and add your Serper API key:

```env
SERPER_API_KEY=your_actual_api_key_here
MAX_CONCURRENCY=1
MIN_DELAY_MS=5000
MAX_DELAY_MS=20000
REQUEST_TIMEOUT_MS=30000
RETRY_MAX=5
RETRY_BASE_DELAY_MS=5000
```

**Get your Serper API key**: https://serper.dev (free tier available)

## Usage

```bash
npm run dev input.json
```

This will:
1. Read `input.json`
2. Enrich curators with contact information
3. Generate `input.enriched.json`

### Input Format

```json
{
  "searchDate": "2026-03-18",
  "totalPlaylists": 41,
  "playlists": [
    {
      "id": "playlist-id",
      "name": "Playlist Name",
      "followerCount": 526,
      "spotifyUrl": "https://open.spotify.com/playlist/...",
      "curator": {
        "id": "curator-id",
        "displayName": "Curator Name",
        "profileUrl": "https://open.spotify.com/user/..."
      }
    }
  ]
}
```

### Output Format

```json
{
  "searchDate": "2026-03-18",
  "totalPlaylists": 41,
  "playlists": [
    {
      "enrichedWith": ["instagram", "email"],
      "id": "playlist-id",
      "name": "Playlist Name",
      "followerCount": 526,
      "spotifyUrl": "https://open.spotify.com/playlist/...",
      "curator": {
        "id": "curator-id",
        "displayName": "Curator Name",
        "profileUrl": "https://open.spotify.com/user/...",
        "instagram": "https://instagram.com/username",
        "email": "email@example.com"
      }
    }
  ]
}
```

## How It Works

1. **Extract Unique Curators**: Groups playlists by curator ID
2. **Generate Search Queries**: Creates targeted Google search queries
3. **Search with Serper API**: Retrieves search results with delays
4. **Filter Priority Links**: Prioritizes Instagram, Linktree, Twitter, etc.
5. **Scrape with Playwright**: Extracts emails and social links
6. **Deduplicate & Clean**: Removes duplicates and empty fields
7. **Apply to Playlists**: Copies enriched data to all playlists with same curator

## Anti-Bot Features

- ✅ Random delays (5-20 seconds between requests)
- ✅ User agent rotation (20+ different agents)
- ✅ Exponential backoff on failures
- ✅ Low concurrency (1 curator at a time)
- ✅ Request timeout protection
- ✅ Query caching

## Resume Capability

The tool saves checkpoints in `.cache/checkpoint.json`. If interrupted:

1. Run the same command again
2. Already processed curators will be skipped
3. Progress continues from last checkpoint

## Contact Types Detected

- `instagram`
- `email`
- `twitter`
- `youtube`
- `tiktok`
- `linktree`
- `whatsapp`

## Performance

- **Expected Duration**: 5-15 minutes for 41 curators (with delays)
- **API Calls**: ~5 queries per curator + selective scraping
- **Safety**: Designed to avoid triggering rate limits or CAPTCHAs

## Notes

- Some curators may not have findable contact info (returns empty `enrichedWith: []`)
- Accuracy is secondary to safety and stability
- All playlists are preserved in output (same count as input)
- If multiple playlists share a curator, enriched data is copied to all

## Troubleshooting

### "SERPER_API_KEY is required"
- Get API key from https://serper.dev
- Add it to `.env` file

### Browser fails to launch
- Run: `npx playwright install chromium`

### Rate limiting errors
- Increase `MIN_DELAY_MS` and `MAX_DELAY_MS` in `.env`
- The tool will automatically retry with exponential backoff

## License

MIT
