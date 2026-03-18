package utils

import (
	"curator-finder/models"
	"encoding/json"
	"os"
	"path/filepath"
)

func DeduplicateAgainstHistory(newPlaylists []models.Playlist, playlistsDir string) ([]models.Playlist, error) {
	historicalIDs, err := LoadHistoricalPlaylists(playlistsDir)
	if err != nil {
		return nil, err
	}

	deduplicated := make([]models.Playlist, 0)
	for _, pl := range newPlaylists {
		if !historicalIDs[pl.ID] {
			deduplicated = append(deduplicated, pl)
		}
	}

	return deduplicated, nil
}

func LoadHistoricalPlaylists(playlistsDir string) (map[string]bool, error) {
	historicalIDs := make(map[string]bool)

	files, err := filepath.Glob(filepath.Join(playlistsDir, "*.json"))
	if err != nil {
		return historicalIDs, nil
	}

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		var outputFile models.OutputFile
		err = json.Unmarshal(data, &outputFile)
		if err != nil {
			var legacyFile models.HistoricalFile
			err = json.Unmarshal(data, &legacyFile)
			if err != nil {
				continue
			}
			for _, pl := range legacyFile.Playlists {
				historicalIDs[pl.ID] = true
			}
		} else {
			for _, pl := range outputFile.Playlists {
				historicalIDs[pl.ID] = true
			}
		}
	}

	return historicalIDs, nil
}

func CountHistoricalPlaylists(playlistsDir string) (int, error) {
	historicalIDs, err := LoadHistoricalPlaylists(playlistsDir)
	if err != nil {
		return 0, err
	}
	return len(historicalIDs), nil
}
