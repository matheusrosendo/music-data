package main

import (
	"curator-finder/config"
	"curator-finder/models"
	"curator-finder/spotify"
	"curator-finder/utils"
	"fmt"
	"sort"
	"time"
)

func main() {
	fmt.Printf("🕐 Started at: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	cfg, err := config.Load("../.env")
	if err != nil {
		fmt.Println("Error loading configuration:", err)
		return
	}

	fmt.Println("Authenticating with Spotify...")
	client, err := spotify.NewClient(cfg.SpotifyClientID, cfg.SpotifyClientSecret)
	if err != nil {
		fmt.Println("Error authenticating:", err)
		return
	}
	fmt.Println("✓ Authenticated successfully")

	fmt.Println("\nLoading keywords...")
	keywords, err := utils.LoadKeywords(cfg.KeywordsFile)
	if err != nil {
		fmt.Println("Error loading keywords:", err)
		return
	}
	fmt.Printf("✓ Loaded %d keywords\n", len(keywords))

	fmt.Println("\nSearching for playlists...")
	allPlaylists := searchAllKeywords(client, keywords, cfg)
	fmt.Printf("✓ Found %d unique playlists\n", len(allPlaylists))

	fmt.Println("\nFiltering playlists...")
	filtered := filterPlaylists(allPlaylists, cfg)
	fmt.Printf("✓ %d playlists passed initial filters\n", len(filtered))

	fmt.Println("\nEnriching playlist data...")
	enriched := enrichPlaylists(client, filtered, cfg)
	fmt.Printf("✓ Enriched %d playlists\n", len(enriched))

	fmt.Println("\nSorting by last updated...")
	sort.Slice(enriched, func(i, j int) bool {
		return enriched[i].LastUpdated > enriched[j].LastUpdated
	})

	fmt.Println("\nDeduplicating against historical data...")
	deduplicated, err := utils.DeduplicateAgainstHistory(enriched, cfg.PlaylistsOutputDir)
	if err != nil {
		fmt.Println("Error during deduplication:", err)
		return
	}
	duplicateCount := len(enriched) - len(deduplicated)
	fmt.Printf("✓ %d new playlists (removed %d duplicates)\n", len(deduplicated), duplicateCount)

	if len(deduplicated) == 0 {
		historicalCount, _ := utils.CountHistoricalPlaylists(cfg.PlaylistsOutputDir)
		if duplicateCount > 0 {
			fmt.Printf("\n✓ No new playlists found. All %d discovered playlists already exist in historical data (%d total historical playlists).\n", duplicateCount, historicalCount)
		} else {
			fmt.Printf("\n✓ No new playlists found. Historical data contains %d playlists.\n", historicalCount)
		}
		return
	}

	fmt.Println("\nSaving results...")
	filename, err := utils.SaveResults(deduplicated, cfg.PlaylistsOutputDir)
	if err != nil {
		fmt.Println("Error saving results:", err)
		return
	}

	fmt.Printf("✓ Saved to: %s\n", filename)
	fmt.Printf("\n🎉 Complete! Discovered %d new playlists\n", len(deduplicated))
}

func searchAllKeywords(client *spotify.Client, keywords []string, cfg *config.Config) map[string]*models.SpotifyPlaylistSimple {
	allPlaylists := make(map[string]*models.SpotifyPlaylistSimple)

	for i, keyword := range keywords {
		fmt.Printf("  [%d/%d] Searching: %s\n", i+1, len(keywords), keyword)
		playlists, err := client.SearchPlaylists(keyword, cfg.Market)
		if err != nil {
			fmt.Printf("  ✗ Error: %v\n", err)
			continue
		}

		for _, pl := range playlists {
			if _, exists := allPlaylists[pl.ID]; !exists {
				allPlaylists[pl.ID] = &pl
			}
		}
	}

	return allPlaylists
}

func filterPlaylists(playlists map[string]*models.SpotifyPlaylistSimple, cfg *config.Config) []*models.SpotifyPlaylistSimple {
	filtered := make([]*models.SpotifyPlaylistSimple, 0)
	spotifyOfficial := 0

	for _, pl := range playlists {
		if pl.Owner.ID == "spotify" || pl.Owner.DisplayName == "Spotify" {
			spotifyOfficial++
			continue
		}

		filtered = append(filtered, pl)
	}

	if spotifyOfficial > 0 {
		fmt.Printf("  Filtered out: %d Spotify official\n", spotifyOfficial)
	}

	return filtered
}

func enrichPlaylists(client *spotify.Client, playlists []*models.SpotifyPlaylistSimple, cfg *config.Config) []models.Playlist {
	enriched := make([]models.Playlist, 0)
	stats := map[string]int{
		"lowFollowers":  0,
		"highFollowers": 0,
		"lowTracks":     0,
		"errors":        0,
	}

	for i, pl := range playlists {
		if i%10 == 0 && i > 0 {
			totalFiltered := stats["lowFollowers"] + stats["highFollowers"] + stats["lowTracks"] + stats["errors"]
			fmt.Printf("  [%d/%d] Progress: %d enriched, %d filtered out | %d by min_followers, %d by max_followers, %d by min_tracks, %d errors\n",
				i, len(playlists), len(enriched), totalFiltered,
				stats["lowFollowers"], stats["highFollowers"], stats["lowTracks"], stats["errors"])
		}

		fullPlaylist, err := client.GetPlaylistDetails(pl.ID)
		if err != nil {
			stats["errors"]++
			continue
		}

		if fullPlaylist.Tracks.Total < cfg.MinTracks {
			stats["lowTracks"]++
			continue
		}

		if fullPlaylist.Followers.Total < cfg.MinFollowers {
			stats["lowFollowers"]++
			continue
		}

		if fullPlaylist.Followers.Total > cfg.MaxFollowers {
			stats["highFollowers"]++
			continue
		}

		playlist := convertToPlaylist(fullPlaylist, cfg)
		enriched = append(enriched, playlist)
	}

	if stats["lowTracks"]+stats["lowFollowers"]+stats["highFollowers"]+stats["errors"] > 0 {
		fmt.Printf("  Filtered during enrichment: %d low tracks, %d low followers, %d high followers, %d errors\n",
			stats["lowTracks"], stats["lowFollowers"], stats["highFollowers"], stats["errors"])
	}

	return enriched
}

func convertToPlaylist(sp *models.SpotifyPlaylistFull, cfg *config.Config) models.Playlist {
	lastUpdated := ""
	if len(sp.Tracks.Items) > 0 {
		lastUpdated = sp.Tracks.Items[0].AddedAt[:10]
	}

	sampleTracks := make([]models.SampleTrack, 0)
	maxSamples := cfg.SampleTracksCount
	if len(sp.Tracks.Items) < maxSamples {
		maxSamples = len(sp.Tracks.Items)
	}

	for i := 0; i < maxSamples; i++ {
		track := sp.Tracks.Items[i].Track
		artistName := ""
		if len(track.Artists) > 0 {
			artistName = track.Artists[0].Name
		}

		sampleTracks = append(sampleTracks, models.SampleTrack{
			Name:   track.Name,
			Artist: artistName,
			ID:     track.ID,
		})
	}

	contactHints := utils.ExtractContactHints(sp.Description)

	return models.Playlist{
		ID:            sp.ID,
		Name:          sp.Name,
		Description:   sp.Description,
		FollowerCount: sp.Followers.Total,
		TrackCount:    sp.Tracks.Total,
		LastUpdated:   lastUpdated,
		SpotifyURL:    sp.ExternalURLs.Spotify,
		Curator: models.Curator{
			ID:           sp.Owner.ID,
			DisplayName:  sp.Owner.DisplayName,
			ProfileURL:   sp.Owner.ExternalURLs.Spotify,
			ContactHints: contactHints,
		},
		SampleTracks: sampleTracks,
	}
}
