package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/echtoplasm/pbbg/internal/game"
	"github.com/echtoplasm/pbbg/internal/middleware"
	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

const (
	writeTimeout = 5 * time.Second
	readTimeout  = 60 * time.Second
)

type WSHandler struct {
	engine *game.Engine
}

func NewWSHandler(engine *game.Engine) *WSHandler {
	return &WSHandler{engine: engine}
}

// GET /ws — upgrades to WebSocket, requires valid JWT in Authorization header.
func (h *WSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	playerID, ok := middleware.PlayerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: false,
	})
	if err != nil {
		slog.Error("ws: accept failed", "err", err, "player_id", playerID)
		return
	}
	defer conn.CloseNow()

	slog.Info("ws: player connected", "player_id", playerID)
	h.engine.PlayerConnected(playerID, conn)
	defer h.engine.PlayerDisconnected(playerID)

	h.readLoop(r.Context(), conn, playerID)
}

// readLoop reads incoming messages from the player and forwards them to the engine.
func (h *WSHandler) readLoop(ctx context.Context, conn *websocket.Conn, playerID string) {
	for {
		ctx, cancel := context.WithTimeout(ctx, readTimeout)
		defer cancel()

		var msg json.RawMessage
		if err := wsjson.Read(ctx, conn, &msg); err != nil {
			slog.Info("ws: player disconnected", "player_id", playerID, "reason", err)
			return
		}

		h.engine.HandleMessage(playerID, msg)
	}
}
