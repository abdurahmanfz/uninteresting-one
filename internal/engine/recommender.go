package engine

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"uninteresting-one/internal/domain"
)

const minShuffleUnit = 1e-9

// Recommender filters, scores, and weighted-shuffles songs for a listener.
type Recommender struct {
	rng *rand.Rand
}

type scoredCandidate struct {
	song       domain.Song
	shuffleKey float64
}

// NewRecommender constructs a Recommender using the supplied *rand.Rand.
// If rng is nil, a randomly seeded PCG generator is created.
func NewRecommender(rng *rand.Rand) *Recommender {
	if rng == nil {
		rng = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	return &Recommender{rng: rng}
}

// GenerateShuffledPlaylist executes the 4-stage recommendation and weighted-shuffle pipeline:
// 1. Hard exclusion gate for blocked primary or featured artists.
// 2. Tag affinity scoring against user interests.
// 3. Efraimidis-Spirakis weighted random key generation.
// 4. Descending re-ranking and safe slicing to limit.
func (r *Recommender) GenerateShuffledPlaylist(user domain.User, catalog []domain.Song, limit int) domain.Playlist {
	playlist := domain.Playlist{
		ID:     fmt.Sprintf("playlist-%s", user.ID),
		UserID: user.ID,
		Songs:  []domain.Song{},
	}

	if limit <= 0 || len(catalog) == 0 {
		return playlist
	}

	candidates := make([]scoredCandidate, 0, len(catalog))
	for _, song := range catalog {
		// Stage 1: Hard Exclusion Gate (Compliance Filter).
		if isSongBlocked(user, song) {
			continue
		}

		// Stage 2: Affinity Scoring.
		affinity := scoreAffinity(user.Interests, song.Tags)
		if affinity <= 0 {
			continue
		}

		// Stage 3: Weighted Random Shuffle (Efraimidis-Spirakis Algorithm).
		shuffleKey := r.weightedShuffleKey(affinity)
		candidates = append(candidates, scoredCandidate{
			song:       song,
			shuffleKey: shuffleKey,
		})
	}

	// Stage 4: Re-ranking & Slicing.
	slices.SortFunc(candidates, func(a, b scoredCandidate) int {
		if order := cmp.Compare(b.shuffleKey, a.shuffleKey); order != 0 {
			return order
		}
		return cmp.Compare(a.song.ID, b.song.ID)
	})

	resultLen := min(limit, len(candidates))
	playlist.Songs = make([]domain.Song, resultLen)
	for i := range resultLen {
		playlist.Songs[i] = candidates[i].song
	}

	return playlist
}

func isSongBlocked(user domain.User, song domain.Song) bool {
	if user.IsArtistBlocked(song.PrimaryArtistID) {
		return true
	}
	for _, featID := range song.FeaturedArtistIDs {
		if user.IsArtistBlocked(featID) {
			return true
		}
	}
	return false
}

func scoreAffinity(interests map[string]float64, tags []string) float64 {
	var total float64
	for _, tag := range tags {
		total += interests[tag]
	}
	return total
}

func (r *Recommender) weightedShuffleKey(affinity float64) float64 {
	var u float64
	if r.rng != nil {
		u = r.rng.Float64()
	} else {
		u = rand.Float64()
	}
	// Clamp zero to prevent 0^(1/affinity) edge cases when rng.Float64() returns 0.0.
	if u <= 0 {
		u = minShuffleUnit
	}
	return math.Pow(u, 1.0/affinity)
}
