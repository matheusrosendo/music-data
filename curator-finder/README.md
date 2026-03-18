# Spotify Curator Finder

Discovers Brazilian independent music playlists and curators on Spotify for pitching opportunities.

## Features

- Searches 145 keywords related to Brazilian indie/MPB/folk/alternative music
- Filters playlists by follower count (100-50,000) and track count (10+)
- Extracts contact hints (emails, Instagram handles, URLs, phone numbers) from descriptions
- Deduplicates against historical data
- Sorts by last updated date (most recent first)
- Saves results to dated JSON files with versioning

## Setup

1. Ensure `.env` file exists in parent directory with Spotify credentials
2. Install dependencies:
   ```bash
   go mod download
   ```

## Usage

Run from the curator-finder directory:
```bash
go run main.go
```

## Output

Creates files in `../playlists/` directory:
- `YYYY-MM-DD.json` (e.g., `2026-03-17.json`)
- If file exists: `YYYY-MM-DD_v2.json`, `YYYY-MM-DD_v3.json`, etc.

## Output Format

```json
{
  "searchDate": "2026-03-17",
  "totalPlaylists": 45,
  "playlists": [
    {
      "id": "playlist_id",
      "name": "Indie Brasileiro 2026",
      "description": "...",
      "followerCount": 1234,
      "trackCount": 56,
      "lastUpdated": "2026-03-15",
      "spotifyUrl": "https://open.spotify.com/playlist/xxx",
      "curator": {
        "id": "user_id",
        "displayName": "Curator Name",
        "profileUrl": "https://open.spotify.com/user/xxx",
        "contactHints": ["email@example.com", "@instagram"]
      },
      "sampleTracks": [...]
    }
  ]
}
```

## Workflow

1. Authenticates with Spotify API
2. Loads 145 keywords from `../keywords.json`
3. Searches each keyword (max 50 results per keyword)
4. Deduplicates by playlist ID
5. Filters by criteria (followers, tracks, excludes Spotify official)
6. Enriches with full playlist details
7. Extracts contact hints using regex patterns
8. Sorts by last updated date (DESC)
9. Deduplicates against all historical files in `../playlists/`
10. Saves only new playlists to dated file

## Contact Hint Extraction

Regex patterns extract:
- Email addresses: `user@domain.com`
- Instagram handles: `@username`
- URLs: `https://example.com`
- Phone numbers: `11 98765-4321`

Success rate: ~20-40% of indie playlists include some contact info
