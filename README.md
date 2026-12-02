# The Uninteresting One

A clean, modular, zero-dependency Go (1.22+) music recommendation and weighted-shuffle playlist engine that balances **soft genre taste signals** against **strict artist exclusion compliance**.

---

## Overview: Hard Exclusions vs. Soft Taste Signals

Recommendation engines often fail users when soft collaborative or genre weights overpower explicit negative feedback—allowing a muted artist to sneak back into a playlist because their track scores high on `"metal"` or appears as a guest feature on a `"jazz"` collaboration.

**The Uninteresting One** separates these concerns cleanly:

1. **Hard Exclusions (Compliance First):** Clicking *"Don't show this artist"* places the artist ID in an $O(1)$ blocklist (`map[string]bool`). Any song where that artist is the **primary** or a **featured** contributor is strictly vetoed before scoring begins.
2. **Soft Taste Signals (Weighted Discovery):** Surviving tracks are scored by summing the listener's tag affinity weights (`0.0`–`1.0`) and shuffled using the **Efraimidis–Spirakis** weighted random sampling algorithm so higher-affinity genres surface near the top while still preserving organic shuffle variety.

---

## 4-Stage Pipeline Architecture

```mermaid
flowchart TD
    A["Input: User, Song Catalog, Limit"] --> B["Stage 1: Hard Exclusion Gate<br/>Veto if PrimaryArtistID or FeaturedArtistIDs<br/>is in User.BlockedArtistIDs"]
    B -- Blocked --> X["Discard Song"]
    B -- Allowed --> C["Stage 2: Affinity Scoring<br/>Sum User.Interests weights for Song.Tags"]
    C -- "affinity <= 0" --> Y["Discard Unmatched Track"]
    C -- "affinity > 0" --> D["Stage 3: Efraimidis-Spirakis Shuffle<br/>u in (0, 1), clamp 0 to 1e-9<br/>key = u ^ (1.0 / affinity)"]
    D --> E["Stage 4: Re-ranking & Slicing<br/>Sort descending by key, slice to limit"]
    E --> F["Output: domain.Playlist"]
```

---

## Project Structure

```text
uninteresting-one/
├── go.mod
├── README.md
├── cmd/
│   └── demo/
│       └── main.go
└── internal/
    ├── domain/
    │   └── models.go
    └── engine/
        ├── recommender.go
        └── recommender_test.go
```

---

## Complexity Breakdown

Let $N$ be the number of songs in the catalog, $F$ the maximum number of featured artists per song, $T$ the maximum number of tags per song, and $M$ the number of surviving candidate songs ($M \le N$):

| Operation | Time Complexity | Space Complexity | Notes |
| --- | --- | --- | --- |
| Blocklist lookup (`IsArtistBlocked`) | $O(1)$ average | $O(B)$ | Hash-map lookup over $B$ blocked artist IDs |
| Stage 1 & 2 filtering/scoring | $O(N \cdot (F + T))$ | $O(M)$ | Single pass storing only surviving candidates |
| Stage 3 key generation | $O(M)$ | $O(1)$ extra | One `math/rand/v2` draw + `math.Pow` per survivor |
| Stage 4 weighted sort & slice | $O(M \log M)$ / $O(N \log N)$ worst-case | $O(K)$ output | `slices.SortFunc` descending by `shuffleKey`, sliced to $K = \min(\text{limit}, M)$ |

---

## Quickstart

Run the CLI simulation from inside `uninteresting-one/`:

```bash
go run ./cmd/demo
```

Run the unit test suite with the race detector enabled:

```bash
go test -v -race ./...
```
