# Curator Finder - Usage Guide

## Important Notes

### Rate Limiting
Spotify has strict rate limits. If you see "Too many requests" errors:
- **Wait 1-2 hours** before running again
- The tool includes automatic retry logic with exponential backoff
- Delays are built in (500ms between searches, 100ms between enrichments)

### Expected Runtime
- **~2-3 minutes** for full run (145 keywords)
- Searches: ~72 seconds (145 keywords × 500ms)
- Enrichment: varies based on playlist count

## How to Run

```bash
cd curator-finder
go run main.go
```

## What It Does

1. **Authenticates** with Spotify using credentials from `../.env`
2. **Loads** 145 keywords from `../keywords.json`
3. **Searches** each keyword for playlists
   - Deduplicates by playlist ID
   - Filters out Spotify official playlists
4. **Enriches** playlist data
   - Gets full details for each playlist
   - Filters by followers (50-50,000)
   - Filters by track count (≥10)
   - Extracts contact hints from descriptions
5. **Sorts** by last updated date (most recent first)
6. **Deduplicates** against all historical files in `../playlists/`
7. **Saves** only new playlists to `../playlists/YYYY-MM-DD.json`

## Output Location

Results are saved to `../playlists/` with automatic versioning:
- First run today: `2026-03-17.json`
- Second run: `2026-03-17_v2.json`
- Third run: `2026-03-17_v3.json`

## What You Get

Each playlist entry includes:
- **Basic info**: name, description, follower count, track count
- **URLs**: Spotify playlist link
- **Curator**: display name, profile URL, contact hints
- **Sample tracks**: 5 tracks to verify content relevance
- **Last updated**: date for sorting by activity

## Contact Hints

The tool automatically extracts from playlist descriptions:
- Email addresses
- Instagram handles (@username)
- Website URLs
- Phone numbers

Success rate: ~20-40% of indie playlists include contact info

## Troubleshooting

### "Too many requests"
Wait 1-2 hours. Spotify enforces per-IP rate limits.

### "No new playlists found"
All discovered playlists already exist in historical data. This is normal if you run frequently.

### Low playlist count
If you get very few playlists, check:
- Follower range (50-50,000) might be too restrictive
- Adjust in `main.go` lines 205-213
