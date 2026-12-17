package coach

import (
	"strings"
	"sync"

	"kibitz/chess"
)

type Book struct {
	mu    sync.RWMutex
	names map[string]string
	known map[string]bool
	ready bool
}

func NewBook() *Book {
	return &Book{names: map[string]string{}, known: map[string]bool{}}
}

func (b *Book) Load(tsv string) {
	names := map[string]string{}
	known := map[string]bool{}
	for _, line := range strings.Split(tsv, "\n") {
		parts := strings.Split(strings.TrimSpace(line), "\t")
		if len(parts) < 3 {
			continue
		}
		pos := chess.Start()
		ok := true
		for _, tok := range strings.Fields(parts[2]) {
			if strings.HasSuffix(tok, ".") {
				continue
			}
			if i := strings.LastIndexByte(tok, '.'); i >= 0 {
				tok = tok[i+1:]
			}
			m, good := pos.ParseSAN(tok)
			if !good {
				ok = false
				break
			}
			pos = pos.Make(m)
			known[pos.Key()] = true
		}
		if ok {
			names[pos.Key()] = parts[1]
		}
	}
	b.mu.Lock()
	b.names, b.known, b.ready = names, known, true
	b.mu.Unlock()
}

func (b *Book) Lookup(p *chess.Position) (bool, string) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	k := p.Key()
	return b.known[k], b.names[k]
}

func (b *Book) Size() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.known)
}
