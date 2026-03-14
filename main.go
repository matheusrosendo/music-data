package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type SpotifyAlbum struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ReleaseDate string `json:"release_date"`
	Images      []struct {
		URL string `json:"url"`
	} `json:"images"`
	ExternalURLs struct {
		Spotify string `json:"spotify"`
	} `json:"external_urls"`
	AlbumType string `json:"album_type"`
}

type SpotifyArtistAlbumsResponse struct {
	Items []SpotifyAlbum `json:"items"`
	Next  *string        `json:"next"`
}

type SpotifyTrack struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ExternalURLs struct {
		Spotify string `json:"spotify"`
	} `json:"external_urls"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
}

type SpotifyAlbumTracksResponse struct {
	Items []SpotifyTrack `json:"items"`
	Next  *string        `json:"next"`
}

type Song struct {
	Slug           string    `json:"slug"`
	Title          string    `json:"title"`
	BandName       string    `json:"bandName"`
	CoverArt       string    `json:"coverArt"`
	ReleaseDate    string    `json:"releaseDate"`
	Year           int       `json:"year"`
	Streaming      Streaming `json:"streaming"`
	YoutubeVideoID string    `json:"youtubeVideoId"`
	Lyrics         string    `json:"lyrics"`
	Credits        Credits   `json:"credits"`
}

type Streaming struct {
	Spotify      string `json:"spotify"`
	SpotifyEmbed string `json:"spotifyEmbed"`
	AppleMusic   string `json:"appleMusic"`
}

type Credits struct {
	Producer       string `json:"producer"`
	MusicPublisher string `json:"musicPublisher"`
	Lyricist       string `json:"lyricist"`
	Composer       string `json:"composer"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file:", err)
		return
	}

	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	clientSecret := os.Getenv("SPOTIFY_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		fmt.Println("Missing Spotify credentials in .env file")
		return
	}

	token, err := getSpotifyToken(clientID, clientSecret)
	if err != nil {
		fmt.Println("Error getting Spotify token:", err)
		return
	}

	fmt.Println("Successfully authenticated with Spotify")

	artistsData, err := os.ReadFile("artists_ids.json")
	if err != nil {
		fmt.Println("Error reading artists_ids.json:", err)
		return
	}

	var artists []Artist
	err = json.Unmarshal(artistsData, &artists)
	if err != nil {
		fmt.Println("Error parsing artists_ids.json:", err)
		return
	}

	for _, artist := range artists {
		fmt.Printf("\nProcessing artist: %s (ID: %s)\n", artist.Name, artist.ID)
		err := processArtist(artist, token)
		if err != nil {
			fmt.Printf("Error processing artist %s: %v\n", artist.Name, err)
			continue
		}
	}

	fmt.Println("\nProcessing complete!")
}

func getSpotifyToken(clientID, clientSecret string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)

	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to get token: %s", string(body))
	}

	var tokenResp TokenResponse
	err = json.Unmarshal(body, &tokenResp)
	if err != nil {
		return "", err
	}

	return tokenResp.AccessToken, nil
}

func processArtist(artist Artist, token string) error {
	albums, err := getArtistAlbums(artist.ID, token)
	if err != nil {
		return err
	}

	fmt.Printf("Found %d albums/singles for %s\n", len(albums), artist.Name)

	var songs []Song

	for _, album := range albums {
		tracks, err := getAlbumTracks(album.ID, token)
		if err != nil {
			fmt.Printf("Error getting tracks for album %s: %v\n", album.Name, err)
			continue
		}

		for _, track := range tracks {
			song := convertToSong(track, album, artist.Name)
			songs = append(songs, song)
			fmt.Printf("  - Added: %s\n", track.Name)
		}

		time.Sleep(100 * time.Millisecond)
	}

	if len(songs) > 0 {
		filename := fmt.Sprintf("%s_songs.json", slugify(artist.Name))
		err = saveSongsToFile(songs, filename)
		if err != nil {
			return err
		}
		fmt.Printf("Saved %d songs to %s\n", len(songs), filename)
	}

	return nil
}

func getArtistAlbums(artistID, token string) ([]SpotifyAlbum, error) {
	var allAlbums []SpotifyAlbum
	nextURL := fmt.Sprintf("https://api.spotify.com/v1/artists/%s/albums?include_groups=album,single", artistID)

	for nextURL != "" {
		req, err := http.NewRequest("GET", nextURL, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("failed to get albums: %s", string(body))
		}

		var albumsResp SpotifyArtistAlbumsResponse
		err = json.Unmarshal(body, &albumsResp)
		if err != nil {
			return nil, err
		}

		allAlbums = append(allAlbums, albumsResp.Items...)

		if albumsResp.Next != nil {
			nextURL = *albumsResp.Next
			time.Sleep(100 * time.Millisecond)
		} else {
			nextURL = ""
		}
	}

	return allAlbums, nil
}

func getAlbumTracks(albumID, token string) ([]SpotifyTrack, error) {
	var allTracks []SpotifyTrack
	nextURL := fmt.Sprintf("https://api.spotify.com/v1/albums/%s/tracks", albumID)

	for nextURL != "" {
		req, err := http.NewRequest("GET", nextURL, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("failed to get tracks: %s", string(body))
		}

		var tracksResp SpotifyAlbumTracksResponse
		err = json.Unmarshal(body, &tracksResp)
		if err != nil {
			return nil, err
		}

		allTracks = append(allTracks, tracksResp.Items...)

		if tracksResp.Next != nil {
			nextURL = *tracksResp.Next
			time.Sleep(100 * time.Millisecond)
		} else {
			nextURL = ""
		}
	}

	return allTracks, nil
}

func convertToSong(track SpotifyTrack, album SpotifyAlbum, bandName string) Song {
	slug := slugify(track.Name)

	coverArt := ""
	if len(album.Images) > 0 {
		coverArt = album.Images[0].URL
	}

	year := 0
	if len(album.ReleaseDate) >= 4 {
		fmt.Sscanf(album.ReleaseDate[:4], "%d", &year)
	}

	spotifyURL := track.ExternalURLs.Spotify
	spotifyEmbed := ""
	if strings.Contains(spotifyURL, "/track/") {
		spotifyEmbed = strings.Replace(spotifyURL, "open.spotify.com/", "open.spotify.com/embed/", 1)
	}

	return Song{
		Slug:        slug,
		Title:       track.Name,
		BandName:    bandName,
		CoverArt:    coverArt,
		ReleaseDate: album.ReleaseDate,
		Year:        year,
		Streaming: Streaming{
			Spotify:      spotifyURL,
			SpotifyEmbed: spotifyEmbed,
			AppleMusic:   "",
		},
		YoutubeVideoID: "",
		Lyrics:         "[Letras em breve]",
		Credits: Credits{
			Producer:       "",
			MusicPublisher: "",
			Lyricist:       "",
			Composer:       "",
		},
	}
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")

	var result bytes.Buffer
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}

	slug := result.String()
	slug = strings.Trim(slug, "-")

	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}

	return slug
}

func saveSongsToFile(songs []Song, filename string) error {
	data, err := json.MarshalIndent(songs, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
