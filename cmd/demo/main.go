package main

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"uninteresting-one/internal/domain"
	"uninteresting-one/internal/engine"
)

func main() {
	// 1. Initialize listener with weighted genre interests.
	user := domain.User{
		ID: "listener-01",
		Interests: map[string]float64{
			"metal":    0.95,
			"hardcore": 0.90,
			"k-pop":    0.80,
			"jazz":     0.75,
		},
	}

	// 2. Build sample catalog with matching tracks, an unmatched track,
	//    a primary track by a boycotted artist, and a collaboration featuring them.
	boycottedArtist := "artist-boycotted"
	catalog := []domain.Song{
		{
			ID:              "trk-01",
			Title:           "Obsidian Riff",
			PrimaryArtistID: "artist-steel-echo",
			Tags:            []string{"metal", "hardcore"},
		},
		{
			ID:              "trk-02",
			Title:           "Midnight Velocity",
			PrimaryArtistID: "artist-neon-pulse",
			Tags:            []string{"k-pop"},
		},
		{
			ID:              "trk-03",
			Title:           "Brass & Rain",
			PrimaryArtistID: "artist-velvet-quartet",
			Tags:            []string{"jazz"},
		},
		{
			ID:              "trk-04",
			Title:           "Concrete Riot",
			PrimaryArtistID: "artist-iron-pit",
			Tags:            []string{"hardcore"},
		},
		{
			ID:              "trk-05",
			Title:           "Highway Porch",
			PrimaryArtistID: "artist-prairie-sun",
			Tags:            []string{"country", "pop"},
		},
		{
			ID:              "trk-06",
			Title:           "Crown of Rust",
			PrimaryArtistID: boycottedArtist,
			Tags:            []string{"metal"},
		},
		{
			ID:                "trk-07",
			Title:             "Smoky Detour (feat. Boycotted)",
			PrimaryArtistID:   "artist-blue-note",
			FeaturedArtistIDs: []string{boycottedArtist},
			Tags:              []string{"jazz"},
		},
	}

	// 3. Simulate the user clicking "Don't show this artist".
	user.BlockArtist(boycottedArtist)

	// 4. Generate and print the weighted-shuffled playlist using a randomized RNG.
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	recommender := engine.NewRecommender(rng)
	playlist := recommender.GenerateShuffledPlaylist(user, catalog, 10)

	fmt.Printf("The Uninteresting One — Playlist %q for %s\n", playlist.ID, playlist.UserID)
	fmt.Printf("Blocked artists: %s\n", boycottedArtist)
	fmt.Println(strings.Repeat("-", 68))

	for idx, song := range playlist.Songs {
		feat := ""
		if len(song.FeaturedArtistIDs) > 0 {
			feat = fmt.Sprintf(" (feat. %s)", strings.Join(song.FeaturedArtistIDs, ", "))
		}
		fmt.Printf("%d. [%s] %s — %s%s  tags=%v\n",
			idx+1, song.ID, song.Title, song.PrimaryArtistID, feat, song.Tags)
	}
}
