package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"kibitz/coach"
)

const MaxGames = 10

type History struct {
	mu    sync.Mutex
	path  string
	games []coach.Review
}

func LoadHistory(path string) *History {
	h := &History{path: path}
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &h.games)
	}
	if len(h.games) > MaxGames {
		h.games = h.games[:MaxGames]
	}
	return h
}

func Worth(r *coach.Review) bool {
	u, _ := r.Graded()
	return len(r.Moves) >= 6 && u >= 3
}

func (h *History) Put(r coach.Review) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i := range h.games {
		if h.games[i].ID == r.ID {
			h.games = append(h.games[:i], h.games[i+1:]...)
			break
		}
	}
	h.games = append([]coach.Review{r}, h.games...)
	if len(h.games) > MaxGames {
		h.games = h.games[:MaxGames]
	}
}

func (h *History) Games() []coach.Review {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]coach.Review(nil), h.games...)
}

func (h *History) Save() error {
	h.mu.Lock()
	data, err := json.Marshal(h.games)
	h.mu.Unlock()
	if err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(h.path), 0o755)
	tmp := h.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, h.path)
}
