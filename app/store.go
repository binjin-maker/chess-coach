package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"kibitz/ui"
	"kibitz/vision"
)

type SetStore struct {
	mu      sync.Mutex
	path    string
	sets    []*vision.PieceSet
	builtin []bool
}

func LoadStore(path string, builtin []byte) *SetStore {
	s := &SetStore{path: path}
	var cs []vision.CompactSet
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &cs)
	}
	have := map[string]bool{}
	for _, c := range cs {
		ps := c.Expand()
		if ps.Ready() {
			s.sets = append(s.sets, ps)
			s.builtin = append(s.builtin, c.Builtin)
			have[c.Name] = true
		}
	}
	var bi []vision.CompactSet
	if len(builtin) > 0 {
		json.Unmarshal(builtin, &bi)
	}
	for _, c := range bi {
		if have[c.Name] {
			continue
		}
		ps := c.Expand()
		if ps.Ready() {
			s.sets = append(s.sets, ps)
			s.builtin = append(s.builtin, true)
		}
	}
	return s
}

func (s *SetStore) Sets() []*vision.PieceSet {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*vision.PieceSet(nil), s.sets...)
}

func (s *SetStore) Learned() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, b := range s.builtin {
		if !b {
			n++
		}
	}
	return n
}

func (s *SetStore) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sets)
}

func (s *SetStore) Add(ps *vision.PieceSet) {
	s.mu.Lock()
	s.sets = append([]*vision.PieceSet{ps}, s.sets...)
	s.builtin = append([]bool{false}, s.builtin...)
	s.mu.Unlock()
	s.Save()
}

func (s *SetStore) ResetLearned(builtin []byte) {
	s.mu.Lock()
	s.sets, s.builtin = nil, nil
	var bi []vision.CompactSet
	json.Unmarshal(builtin, &bi)
	for _, c := range bi {
		ps := c.Expand()
		if ps.Ready() {
			s.sets = append(s.sets, ps)
			s.builtin = append(s.builtin, true)
		}
	}
	s.mu.Unlock()
	s.Save()
}

func (s *SetStore) Save() {
	s.mu.Lock()
	var cs []vision.CompactSet
	for i, ps := range s.sets {
		c := ps.Compact()
		c.Builtin = s.builtin[i]
		cs = append(cs, c)
	}
	s.mu.Unlock()
	data, err := json.Marshal(cs)
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(s.path), 0o755)
	tmp := s.path + ".tmp"
	if os.WriteFile(tmp, data, 0o644) == nil {
		os.Rename(tmp, s.path)
	}
}

type Saved struct {
	Settings ui.AppSettings `json:"settings"`
	X        int            `json:"x"`
	Y        int            `json:"y"`
	HasPos   bool           `json:"hasPos"`
}

func DefaultSaved() Saved {
	return Saved{Settings: ui.AppSettings{Strength: 1, Threads: 1, ShowEval: true, Hints: true, GradeOpp: true, OnTop: true, Coach: true}}
}

func LoadSaved(path string) Saved {
	s := DefaultSaved()
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &s)
	}
	return s
}

func (s Saved) Write(path string) {
	data, _ := json.MarshalIndent(s, "", "  ")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, data, 0o644)
}
