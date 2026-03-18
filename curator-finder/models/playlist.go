package models

type SampleTrack struct {
	Name   string `json:"name"`
	Artist string `json:"artist"`
	ID     string `json:"id"`
}

type Curator struct {
	ID           string   `json:"id"`
	DisplayName  string   `json:"displayName"`
	ProfileURL   string   `json:"profileUrl"`
	ContactHints []string `json:"contactHints"`
}

type Playlist struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Description   string        `json:"description"`
	FollowerCount int           `json:"followerCount"`
	TrackCount    int           `json:"trackCount"`
	LastUpdated   string        `json:"lastUpdated"`
	SpotifyURL    string        `json:"spotifyUrl"`
	Curator       Curator       `json:"curator"`
	SampleTracks  []SampleTrack `json:"sampleTracks"`
}

type OutputFile struct {
	SearchDate     string     `json:"searchDate"`
	TotalPlaylists int        `json:"totalPlaylists"`
	Playlists      []Playlist `json:"playlists"`
}

type HistoricalFile struct {
	Playlists []Playlist `json:"playlists"`
}
