package spotify

import (
	"encoding/json"
	"fmt"
	"curator-finder/models"
)

func (c *Client) GetPlaylistDetails(playlistID string) (*models.SpotifyPlaylistFull, error) {
	playlistURL := fmt.Sprintf("https://api.spotify.com/v1/playlists/%s?fields=id,name,description,owner,tracks.total,tracks.items(added_at,track(id,name,artists)),external_urls,followers,snapshot_id", playlistID)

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
