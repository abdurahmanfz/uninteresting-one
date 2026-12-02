package domain

// User represents a listener with weighted genre interests and a strict artist blocklist.
type User struct {
	ID               string
	Interests        map[string]float64
	BlockedArtistIDs map[string]bool
}

// BlockArtist adds artistID to the user's "Don't show this artist" exclusion set.
// It safely initializes BlockedArtistIDs if it is nil.
func (u *User) BlockArtist(artistID string) {
	if u.BlockedArtistIDs == nil {
		u.BlockedArtistIDs = make(map[string]bool)
	}
	u.BlockedArtistIDs[artistID] = true
}

// IsArtistBlocked reports whether artistID is in the user's blocklist in O(1) time.
func (u User) IsArtistBlocked(artistID string) bool {
	return u.BlockedArtistIDs[artistID]
}

// Song represents a catalog track with primary/featured artist metadata and genre tags.
type Song struct {
	ID                string
	Title             string
	PrimaryArtistID   string
	FeaturedArtistIDs []string
	Tags              []string
}

// Playlist represents a generated sequence of recommended songs for a user.
type Playlist struct {
	ID     string
	UserID string
	Songs  []Song
}
