package spotify

import (
	"curator-finder/models"
	"encoding/json"
	"fmt"
	"net/url"
)

func (c *Client) GetUser(userID string) (*models.SpotifyUser, error) {
	userURL := fmt.Sprintf("https://api.spotify.com/v1/users/%s", userID)

	resp, body, err := c.makeRequest(userURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get user with status %d: %s", resp.StatusCode, string(body))
	}

	var user models.SpotifyUser
	err = json.Unmarshal(body, &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (c *Client) SearchUsers(query string) ([]models.SpotifyUser, error) {
	encodedQuery := url.QueryEscape(query)
	searchURL := fmt.Sprintf("https://api.spotify.com/v1/search?q=%s&type=user&limit=10", encodedQuery)

	resp, body, err := c.makeRequest(searchURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("search failed with status %d: %s", resp.StatusCode, string(body))
	}

	var searchResp models.SpotifyUserSearchResponse
	err = json.Unmarshal(body, &searchResp)
	if err != nil {
		return nil, err
	}

	return searchResp.Users.Items, nil
}

func (c *Client) GetUserPlaylists(userID string) ([]models.SpotifyPlaylistSimple, error) {
	playlistsURL := fmt.Sprintf("https://api.spotify.com/v1/users/%s/playlists?limit=50", userID)

	resp, body, err := c.makeRequest(playlistsURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get user playlists with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Items []models.SpotifyPlaylistSimple `json:"items"`
		Total int                            `json:"total"`
	}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, err
	}

	return result.Items, nil
}
