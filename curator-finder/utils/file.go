package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"curator-finder/models"
)

func LoadKeywords(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var keywords []string
	err = json.Unmarshal(data, &keywords)
	if err != nil {
		return nil, err
	}

	return keywords, nil
}

func SaveResults(playlists []models.Playlist, playlistsDir string) (string, error) {
	err := os.MkdirAll(playlistsDir, 0755)
	if err != nil {
		return "", err
	}

	today := time.Now().Format("2006-01-02")
	filename := filepath.Join(playlistsDir, fmt.Sprintf("%s.json", today))

	version := 1
	for {
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			break
		}
		version++
		filename = filepath.Join(playlistsDir, fmt.Sprintf("%s_v%d.json", today, version))
	}

	output := models.OutputFile{
		SearchDate:     today,
		TotalPlaylists: len(playlists),
		Playlists:      playlists,
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return "", err
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return "", err
	}

	return filename, nil
}

func SaveTempResults(playlists []models.Playlist, playlistsDir string) error {
	err := os.MkdirAll(playlistsDir, 0755)
	if err != nil {
		return err
	}

	filename := filepath.Join(playlistsDir, "temp.json")

	output := models.OutputFile{
		SearchDate:     time.Now().Format("2006-01-02 15:04:05"),
		TotalPlaylists: len(playlists),
		Playlists:      playlists,
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}

	fmt.Printf("💾 Saved %d playlists to temp.json\n", len(playlists))
	return nil
}
