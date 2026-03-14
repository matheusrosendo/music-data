# Music Data Extractor

A Go application that fetches artist and song metadata from Spotify API.

## Setup

1. Make sure you have Go installed (1.21 or later)
2. Install dependencies:
   ```bash
   go mod download
   ```

## Configuration

Create a `.env` file with your Spotify credentials:
```
SPOTIFY_CLIENT_ID=your_client_id
SPOTIFY_CLIENT_SECRET=your_client_secret
```

Create an `artists_ids.json` file with the artists you want to fetch:
```json
[
  {
    "id": "spotify_artist_id",
    "name": "Artist Name"
  }
]
```

## Usage

Run the application:
```bash
go run main.go
```

The application will:
1. Authenticate with Spotify API
2. Read artists from `artists_ids.json`
3. Fetch all albums and tracks for each artist
4. Generate a JSON file named `{artist_name}_songs.json` with song metadata

## Output Format

Each song entry includes:
- `slug`: URL-friendly song title
- `title`: Song name
- `bandName`: Artist name
- `coverArt`: Album cover image URL
- `releaseDate`: Release date
- `year`: Release year
- `streaming`: Spotify URLs and embed links
- `youtubeVideoId`: (placeholder)
- `lyrics`: (placeholder)
- `credits`: (placeholders for producer, publisher, lyricist, composer)
