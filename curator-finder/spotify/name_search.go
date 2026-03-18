package spotify

import (
	"curator-finder/models"
	"encoding/json"
	"fmt"
	"net/url"
)

func (c *Client) SearchPlaylistsByName(query, market string) ([]models.SpotifyPlaylistSimple, error) {
	encodedQuery := url.QueryEscape(query)
	searchURL := fmt.Sprintf("https://api.spotify.com/v1/search?q=%s&type=playlist&market=%s", encodedQuery, market)

	resp, body, err := c.makeRequest(searchURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("search failed with status %d: %s", resp.StatusCode, string(body))
	}

	var searchResp models.SpotifyPlaylistSearchResponse
	err = json.Unmarshal(body, &searchResp)
	if err != nil {
		return nil, err
	}

	return searchResp.Playlists.Items, nil
}
