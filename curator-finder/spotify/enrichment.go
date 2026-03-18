package spotify

import (
	"curator-finder/models"
	"encoding/json"
	"fmt"
)

func (c *Client) GetPlaylistDetails(playlistID string) (*models.SpotifyPlaylistFull, error) {
	// Request playlist with market parameter to access tracks
	playlistURL := fmt.Sprintf("https://api.spotify.com/v1/playlists/%s?market=BR&limit=100", playlistID)

	resp, body, err := c.makeRequest(playlistURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get playlist details with status %d: %s", resp.StatusCode, string(body))
	}

	var playlist models.SpotifyPlaylistFull
	err = json.Unmarshal(body, &playlist)
	if err != nil {
		return nil, err
	}

	return &playlist, nil
}
