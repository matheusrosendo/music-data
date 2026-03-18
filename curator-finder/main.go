package main

import (
	"curator-finder/config"
	"curator-finder/models"
	"curator-finder/spotify"
	"curator-finder/utils"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

func main() {
	playlistFlag := flag.String("p", "", "Display specific playlist by URL, ID, or name search")
	userFlag := flag.String("u", "", "Display specific user by URL, ID, or name search")
	tokenFlag := flag.Bool("t", false, "Retrieve and save authentication token only")
	flag.Parse()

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

	// Handle -t flag for token retrieval only
	if *tokenFlag {
		err := saveToken(client.GetToken())
		if err != nil {
			fmt.Printf("Error saving token: %v\n", err)
			return
		}
		fmt.Println("✓ Token saved to LAST_TOKEN.md")
		return
	}

	// Handle -p flag for direct playlist display
	if *playlistFlag != "" {
		displayPlaylist(client, *playlistFlag, cfg)
		return
	}

	// Handle -u flag for direct user display
	if *userFlag != "" {
		displayUser(client, *userFlag, cfg)
		return
	}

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
		"errors":        0,
	}

	for i, pl := range playlists {
		if i%10 == 0 && i > 0 {
			totalFiltered := stats["lowFollowers"] + stats["highFollowers"] + stats["errors"]
			fmt.Printf("  [%d/%d] Progress: %d enriched, %d filtered out | %d by min_followers, %d by max_followers, %d errors\n",
				i, len(playlists), len(enriched), totalFiltered,
				stats["lowFollowers"], stats["highFollowers"], stats["errors"])
		}

		fullPlaylist, err := client.GetPlaylistDetails(pl.ID)
		if err != nil {
			stats["errors"]++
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

	if stats["lowFollowers"]+stats["highFollowers"]+stats["errors"] > 0 {
		fmt.Printf("  Filtered during enrichment: %d low followers, %d high followers, %d errors\n",
			stats["lowFollowers"], stats["highFollowers"], stats["errors"])
	}

	return enriched
}

func displayPlaylist(client *spotify.Client, input string, cfg *config.Config) {
	playlistID := parsePlaylistInput(input)

	if playlistID == "" {
		fmt.Println("\nSearching for playlist by name...")
		playlists, err := client.SearchPlaylistsByName(input, cfg.Market)
		if err != nil {
			fmt.Printf("Error searching playlists: %v\n", err)
			return
		}

		if len(playlists) == 0 {
			fmt.Printf("No playlists found matching '%s'\n", input)
			return
		}

		// Find best match containing the search term
		var bestMatch *models.SpotifyPlaylistSimple
		searchLower := strings.ToLower(input)
		for i := range playlists {
			if strings.Contains(strings.ToLower(playlists[i].Name), searchLower) {
				bestMatch = &playlists[i]
				break
			}
		}

		if bestMatch == nil {
			bestMatch = &playlists[0]
		}

		playlistID = bestMatch.ID
		fmt.Printf("✓ Found playlist: %s\n", bestMatch.Name)
	}

	fmt.Println("\nFetching playlist details...")
	fullPlaylist, err := client.GetPlaylistDetails(playlistID)
	if err != nil {
		fmt.Printf("Error fetching playlist: %v\n", err)
		return
	}

	playlist := convertToPlaylist(fullPlaylist, cfg)

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Printf("🎵 %s\n", playlist.Name)
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("\n📊 Stats:\n")
	fmt.Printf("   Followers: %d\n", playlist.FollowerCount)
	fmt.Printf("   Tracks: %d\n", playlist.TrackCount)
	fmt.Printf("   Last Updated: %s\n", playlist.LastUpdated)
	fmt.Printf("   URL: %s\n", playlist.SpotifyURL)

	fmt.Printf("\n👤 Curator:\n")
	fmt.Printf("   Name: %s\n", playlist.Curator.DisplayName)
	fmt.Printf("   Profile: %s\n", playlist.Curator.ProfileURL)
	if len(playlist.Curator.ContactHints) > 0 {
		fmt.Printf("   Contact Hints: %v\n", playlist.Curator.ContactHints)
	} else {
		fmt.Printf("   Contact Hints: None found\n")
	}

	if playlist.Description != "" {
		fmt.Printf("\n📝 Description:\n   %s\n", playlist.Description)
	}

	if len(playlist.SampleTracks) > 0 {
		fmt.Printf("\n🎶 Sample Tracks (%d of %d):\n", len(playlist.SampleTracks), playlist.TrackCount)
		for i, track := range playlist.SampleTracks {
			fmt.Printf("   %d. %s - %s\n", i+1, track.Name, track.Artist)
		}
	}

	fmt.Println("\n" + strings.Repeat("=", 80))

	// Pretty print JSON
	fmt.Println("\n📄 Full JSON Data:\n")
	jsonData, err := json.MarshalIndent(playlist, "", "  ")
	if err == nil {
		fmt.Println(string(jsonData))
	}
}

func displayUser(client *spotify.Client, input string, cfg *config.Config) {
	userID := parseUserInput(input)

	if userID == "" {
		fmt.Println("\nSearching for user by name...")
		users, err := client.SearchUsers(input)
		if err != nil {
			fmt.Printf("Error searching users: %v\n", err)
			return
		}

		if len(users) == 0 {
			fmt.Printf("No users found matching '%s'\n", input)
			return
		}

		// Find best match containing the search term
		var bestMatch *models.SpotifyUser
		searchLower := strings.ToLower(input)
		for i := range users {
			if strings.Contains(strings.ToLower(users[i].DisplayName), searchLower) {
				bestMatch = &users[i]
				break
			}
		}

		if bestMatch == nil {
			bestMatch = &users[0]
		}

		userID = bestMatch.ID
		fmt.Printf("✓ Found user: %s\n", bestMatch.DisplayName)
	}

	fmt.Println("\nFetching user details...")
	user, err := client.GetUser(userID)
	if err != nil {
		fmt.Printf("Error fetching user: %v\n", err)
		return
	}

	fmt.Println("\nFetching user playlists...")
	playlists, err := client.GetUserPlaylists(userID)
	if err != nil {
		fmt.Printf("Error fetching playlists: %v\n", err)
		return
	}

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Printf("👤 %s\n", user.DisplayName)
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("\n📊 Stats:\n")
	fmt.Printf("   Followers: %d\n", user.Followers.Total)
	fmt.Printf("   Public Playlists: %d\n", len(playlists))
	fmt.Printf("   Profile URL: %s\n", user.ExternalURLs.Spotify)
	fmt.Printf("   User ID: %s\n", user.ID)

	if len(playlists) > 0 {
		fmt.Printf("\n🎵 Public Playlists:\n")
		for i, pl := range playlists {
			if i >= 20 { // Limit display to first 20
				fmt.Printf("   ... and %d more\n", len(playlists)-20)
				break
			}
			fmt.Printf("   %d. %s (%d followers, %d tracks)\n",
				i+1, pl.Name, pl.Followers.Total, pl.Tracks.Total)
			fmt.Printf("      %s\n", pl.ExternalURLs.Spotify)
		}
	}

	fmt.Println("\n" + strings.Repeat("=", 80))

	// Pretty print JSON
	fmt.Println("\n📄 Full JSON Data:\n")
	userData := map[string]interface{}{
		"user":      user,
		"playlists": playlists,
	}
	jsonData, err := json.MarshalIndent(userData, "", "  ")
	if err == nil {
		fmt.Println(string(jsonData))
	}
}

func parseUserInput(input string) string {
	// Check if it's a URL
	if strings.Contains(input, "open.spotify.com/user/") {
		re := regexp.MustCompile(`user/([a-zA-Z0-9]+)`)
		matches := re.FindStringSubmatch(input)
		if len(matches) > 1 {
			return matches[1]
		}
	}

	// Check if it looks like a user ID (alphanumeric)
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, input); matched && !strings.Contains(input, " ") {
		return input
	}

	// Otherwise, it's a name search
	return ""
}

func parsePlaylistInput(input string) string {
	// Check if it's a URL
	if strings.Contains(input, "open.spotify.com/playlist/") {
		re := regexp.MustCompile(`playlist/([a-zA-Z0-9]+)`)
		matches := re.FindStringSubmatch(input)
		if len(matches) > 1 {
			return matches[1]
		}
	}

	// Check if it looks like a playlist ID (alphanumeric, typically 22 chars)
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9]{22}$`, input); matched {
		return input
	}

	// Otherwise, it's a name search
	return ""
}

func saveToken(token string) error {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	content := fmt.Sprintf("%s = %s\n", timestamp, token)
	return os.WriteFile("LAST_TOKEN.md", []byte(content), 0644)
}

func convertToPlaylist(sp *models.SpotifyPlaylistFull, cfg *config.Config) models.Playlist {
	lastUpdated := ""
	if len(sp.Tracks.Items) > 0 {
		lastUpdated = sp.Tracks.Items[0].AddedAt[:10]
	}

	sampleTracks := make([]models.SampleTrack, 0)
	maxSamples := 5 // Fixed sample count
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
