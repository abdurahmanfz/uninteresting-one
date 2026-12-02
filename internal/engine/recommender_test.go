package engine

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"uninteresting-one/internal/domain"
)

func TestGenerateShuffledPlaylist_TableDriven(t *testing.T) {
	t.Parallel()

	baseInterests := map[string]float64{
		"metal":    0.95,
		"hardcore": 0.90,
		"k-pop":    0.80,
		"jazz":     0.75,
	}

	makeBlockedUser := func(interests map[string]float64, blocked ...string) domain.User {
		u := domain.User{
			ID:        "user-1",
			Interests: interests,
		}
		for _, id := range blocked {
			u.BlockArtist(id)
		}
		return u
	}

	tests := []struct {
		name           string
		user           domain.User
		catalog        []domain.Song
		limit          int
		wantSongIDs    []string
		forbidSongIDs  []string
		wantExactCount int
	}{
		{
			name: "primary artist exclusion vetoes high-affinity metal song",
			user: makeBlockedUser(baseInterests, "artist-canceled"),
			catalog: []domain.Song{
				{
					ID:              "song-canceled-metal",
					Title:           "Iron Betrayal",
					PrimaryArtistID: "artist-canceled",
					Tags:            []string{"metal", "hardcore"},
				},
				{
					ID:              "song-valid-metal",
					Title:           "Steel Horizon",
					PrimaryArtistID: "artist-valid",
					Tags:            []string{"metal"},
				},
			},
			limit:          5,
			wantSongIDs:    []string{"song-valid-metal"},
			forbidSongIDs:  []string{"song-canceled-metal"},
			wantExactCount: 1,
		},
		{
			name: "featured artist safety net vetoes jazz collaboration with blocked guest",
			user: makeBlockedUser(baseInterests, "artist-canceled"),
			catalog: []domain.Song{
				{
					ID:                "song-jazz-collab",
					Title:             "Midnight Detour",
					PrimaryArtistID:   "artist-friendly-jazz",
					FeaturedArtistIDs: []string{"artist-other", "artist-canceled"},
					Tags:              []string{"jazz"},
				},
				{
					ID:              "song-jazz-solo",
					Title:           "Blue Note Drift",
					PrimaryArtistID: "artist-friendly-jazz",
					Tags:            []string{"jazz"},
				},
			},
			limit:          5,
			wantSongIDs:    []string{"song-jazz-solo"},
			forbidSongIDs:  []string{"song-jazz-collab"},
			wantExactCount: 1,
		},
		{
			name: "unmatched taste filtering discards zero-overlap genres",
			user: makeBlockedUser(baseInterests),
			catalog: []domain.Song{
				{
					ID:              "song-country",
					Title:           "Dusty Tractor",
					PrimaryArtistID: "artist-country",
					Tags:            []string{"country", "americana"},
				},
				{
					ID:              "song-kpop",
					Title:           "Neon Pulse",
					PrimaryArtistID: "artist-kpop",
					Tags:            []string{"k-pop"},
				},
			},
			limit:          5,
			wantSongIDs:    []string{"song-kpop"},
			forbidSongIDs:  []string{"song-country"},
			wantExactCount: 1,
		},
		{
			name:           "boundary empty catalog returns empty playlist",
			user:           makeBlockedUser(baseInterests, "artist-canceled"),
			catalog:        nil,
			limit:          10,
			wantExactCount: 0,
		},
		{
			name: "boundary all artists blocked returns empty playlist",
			user: makeBlockedUser(baseInterests, "artist-a", "artist-b"),
			catalog: []domain.Song{
				{
					ID:              "song-1",
					Title:           "Track One",
					PrimaryArtistID: "artist-a",
					Tags:            []string{"metal"},
				},
				{
					ID:                "song-2",
					Title:             "Track Two",
					PrimaryArtistID:   "artist-c",
					FeaturedArtistIDs: []string{"artist-b"},
					Tags:              []string{"jazz"},
				},
			},
			limit:          5,
			wantExactCount: 0,
		},
		{
			name: "boundary user with no interests returns empty playlist",
			user: makeBlockedUser(nil),
			catalog: []domain.Song{
				{
					ID:              "song-1",
					Title:           "Track One",
					PrimaryArtistID: "artist-a",
					Tags:            []string{"metal", "jazz"},
				},
			},
			limit:          5,
			wantExactCount: 0,
		},
		{
			name: "boundary limit exceeding available valid songs returns all valid songs",
			user: makeBlockedUser(baseInterests, "artist-canceled"),
			catalog: []domain.Song{
				{
					ID:              "song-1",
					Title:           "Blast Beat",
					PrimaryArtistID: "artist-1",
					Tags:            []string{"hardcore"},
				},
				{
					ID:              "song-2",
					Title:           "Velvet Chord",
					PrimaryArtistID: "artist-2",
					Tags:            []string{"jazz"},
				},
				{
					ID:              "song-3",
					Title:           "Blocked Track",
					PrimaryArtistID: "artist-canceled",
					Tags:            []string{"metal"},
				},
			},
			limit:          100,
			wantSongIDs:    []string{"song-1", "song-2"},
			forbidSongIDs:  []string{"song-3"},
			wantExactCount: 2,
		},
		{
			name: "boundary non-positive limit returns empty playlist",
			user: makeBlockedUser(baseInterests),
			catalog: []domain.Song{
				{
					ID:              "song-1",
					Title:           "Blast Beat",
					PrimaryArtistID: "artist-1",
					Tags:            []string{"hardcore"},
				},
			},
			limit:          0,
			wantExactCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec := NewRecommender(rand.New(rand.NewPCG(101, 202)))
			got := rec.GenerateShuffledPlaylist(tc.user, tc.catalog, tc.limit)

			if got.UserID != tc.user.ID {
				t.Fatalf("got UserID %q, want %q", got.UserID, tc.user.ID)
			}
			if len(got.Songs) != tc.wantExactCount {
				t.Fatalf("got %d songs, want %d (songs=%+v)", len(got.Songs), tc.wantExactCount, got.Songs)
			}

			gotIDs := make([]string, len(got.Songs))
			for i, song := range got.Songs {
				gotIDs[i] = song.ID
			}

			for _, wantID := range tc.wantSongIDs {
				if !slices.Contains(gotIDs, wantID) {
					t.Errorf("expected song %q in playlist %v", wantID, gotIDs)
				}
			}
			for _, forbidID := range tc.forbidSongIDs {
				if slices.Contains(gotIDs, forbidID) {
					t.Errorf("forbidden song %q appeared in playlist %v", forbidID, gotIDs)
				}
			}
		})
	}
}

func TestGenerateShuffledPlaylist_WeightedShuffleDistribution(t *testing.T) {
	t.Parallel()

	user := domain.User{
		ID: "user-dist",
		Interests: map[string]float64{
			"metal": 0.95,
			"jazz":  0.50,
			"lofi":  0.15,
		},
	}

	catalog := []domain.Song{
		{ID: "high", Title: "Heavy Anthem", PrimaryArtistID: "a1", Tags: []string{"metal"}},
		{ID: "mid", Title: "Blue Note", PrimaryArtistID: "a2", Tags: []string{"jazz"}},
		{ID: "low", Title: "Rainy Tape", PrimaryArtistID: "a3", Tags: []string{"lofi"}},
	}

	rec := NewRecommender(rand.New(rand.NewPCG(42, 1337)))

	const iterations = 1000
	firstCounts := make(map[string]int, len(catalog))
	distinctOrderings := make(map[string]struct{})

	for range iterations {
		pl := rec.GenerateShuffledPlaylist(user, catalog, len(catalog))
		if len(pl.Songs) != len(catalog) {
			t.Fatalf("expected %d songs, got %d", len(catalog), len(pl.Songs))
		}

		firstCounts[pl.Songs[0].ID]++

		ids := make([]string, len(pl.Songs))
		for i, s := range pl.Songs {
			ids[i] = s.ID
		}
		distinctOrderings[strings.Join(ids, ",")] = struct{}{}
	}

	if firstCounts["high"] <= firstCounts["low"]*3 {
		t.Fatalf(
			"expected high-affinity song to lead significantly more often than low-affinity song: high=%d mid=%d low=%d",
			firstCounts["high"], firstCounts["mid"], firstCounts["low"],
		)
	}

	if len(distinctOrderings) < 2 {
		t.Fatalf("expected non-identical orderings across %d runs, got %d distinct ordering(s)", iterations, len(distinctOrderings))
	}
}

func TestUserBlocklistHelpers(t *testing.T) {
	t.Parallel()

	var user domain.User
	if user.IsArtistBlocked("artist-x") {
		t.Fatal("expected uninitialized blocklist to return false")
	}

	user.BlockArtist("artist-x")
	if !user.IsArtistBlocked("artist-x") {
		t.Fatal("expected artist-x to be blocked after BlockArtist")
	}
}
