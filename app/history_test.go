package app

import (
	"path/filepath"
	"testing"

	"kibitz/coach"
)

func TestHistoryKeepsNewestTen(t *testing.T) {
	p := filepath.Join(t.TempDir(), "games.json")
	h := LoadHistory(p)
	for i := 1; i <= 14; i++ {
		h.Put(coach.Review{ID: int64(i), Moves: make([]coach.ReviewMove, 6)})
	}
	h.Put(coach.Review{ID: 9, Opening: "again"})
	if err := h.Save(); err != nil {
		t.Fatal(err)
	}
	g := LoadHistory(p).Games()
	if len(g) != MaxGames || g[0].ID != 9 || g[0].Opening != "again" || g[1].ID != 14 {
		t.Fatalf("bad history order: %d first=%d second=%d", len(g), g[0].ID, g[1].ID)
	}
	seen := map[int64]bool{}
	for _, r := range g {
		if seen[r.ID] {
			t.Fatal("duplicate game")
		}
		seen[r.ID] = true
	}
}
