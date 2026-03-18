package models

type SpotifyUser struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	ExternalURLs struct {
		Spotify string `json:"spotify"`
	} `json:"external_urls"`
	Followers struct {
		Total int `json:"total"`
	} `json:"followers"`
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
	Type string `json:"type"`
	URI  string `json:"uri"`
}

type SpotifyUserSearchResponse struct {
	Users struct {
		Items []SpotifyUser `json:"items"`
		Next  *string       `json:"next"`
	} `json:"users"`
}
