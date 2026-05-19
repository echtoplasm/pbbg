package game

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

// incomingMsg is an action sent by a player.
type incomingMsg struct {
	PlayerID string
	Payload  json.RawMessage
}

// Engine owns the game loop goroutine and all game state.
type Engine struct {
	state      *State
	inbox      chan incomingMsg
	connect    chan *ConnectedPlayer
	disconnect chan string
	tickRate   time.Duration
}

func NewEngine(tickRateMs int) *Engine {
	return &Engine{
		state:      newState(),
		inbox:      make(chan incomingMsg, 256),
		connect:    make(chan *ConnectedPlayer, 32),
		disconnect: make(chan string, 32),
		tickRate:   time.Duration(tickRateMs) * time.Millisecond,
	}
}

// Run starts the game loop — call this in a goroutine.
func (e *Engine) Run(ctx context.Context) {
	ticker := time.NewTicker(e.tickRate)
	defer ticker.Stop()

	slog.Info("game engine started", "tick_rate_ms", e.tickRate.Milliseconds())

	for {
		select {
		case <-ctx.Done():
			slog.Info("game engine shutting down")
			return

		case p := <-e.connect:
			e.state.addPlayer(p.ID, p.Conn)
			slog.Info("engine: player joined", "player_id", p.ID)

		case id := <-e.disconnect:
			e.state.removePlayer(id)
			slog.Info("engine: player left", "player_id", id)

		case msg := <-e.inbox:
			e.handleAction(msg)

		case <-ticker.C:
			e.tick()
		}
	}
}

// PlayerConnected is called by the WS handler when a connection is established.
func (e *Engine) PlayerConnected(playerID string, conn *websocket.Conn) {
	e.connect <- &ConnectedPlayer{ID: playerID, Conn: conn}
}

// PlayerDisconnected is called by the WS handler when a connection closes.
func (e *Engine) PlayerDisconnected(playerID string) {
	e.disconnect <- playerID
}

// HandleMessage is called by the WS handler for each incoming message.
func (e *Engine) HandleMessage(playerID string, payload json.RawMessage) {
	select {
	case e.inbox <- incomingMsg{PlayerID: playerID, Payload: payload}:
	default:
		slog.Warn("engine: inbox full, dropping message", "player_id", playerID)
	}
}

// tick runs once per game tick — this is where game logic will live.
func (e *Engine) tick() {
	players := e.state.allPlayers()
	if len(players) == 0 {
		return
	}

	// TODO: run game simulation, compute state delta, broadcast to players
	update := map[string]any{
		"type":       "tick",
		"player_count": len(players),
	}

	for _, p := range players {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := wsjson.Write(ctx, p.Conn, update); err != nil {
			slog.Warn("engine: failed to write tick to player", "player_id", p.ID, "err", err)
		}
		cancel()
	}
}

// handleAction processes a single player action.
func (e *Engine) handleAction(msg incomingMsg) {
	// TODO: decode msg.Payload into a typed action and dispatch
	slog.Debug("engine: received action", "player_id", msg.PlayerID, "payload", string(msg.Payload))
}
