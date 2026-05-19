package game

import (
	"sync"

	"nhooyr.io/websocket"
)

// State holds all shared, mutable game state.
// All access must go through the Engine's game loop goroutine via channels,
// or be explicitly protected by the mutex here.
type State struct {
	mu      sync.RWMutex
	players map[string]*ConnectedPlayer
}

type ConnectedPlayer struct {
	ID   string
	Conn *websocket.Conn
}

func newState() *State {
	return &State{
		players: make(map[string]*ConnectedPlayer),
	}
}

func (s *State) addPlayer(id string, conn *websocket.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.players[id] = &ConnectedPlayer{ID: id, Conn: conn}
}

func (s *State) removePlayer(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.players, id)
}

func (s *State) getPlayer(id string) (*ConnectedPlayer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.players[id]
	return p, ok
}

func (s *State) allPlayers() []*ConnectedPlayer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*ConnectedPlayer, 0, len(s.players))
	for _, p := range s.players {
		out = append(out, p)
	}
	return out
}
