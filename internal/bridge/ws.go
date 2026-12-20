package bridge

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// The WebSocket protocol (JSON messages):
//
//	client → server  {"id": 1, "method": "Settings", "args": [...]}
//	server → client  {"id": 1, "result": ...} | {"id": 1, "error": "..."}
//	server → client  {"event": "cl:settings", "data": ...}
type wsRequest struct {
	ID     int               `json:"id"`
	Method string            `json:"method"`
	Args   []json.RawMessage `json:"args"`
}

type wsMessage struct {
	ID     int    `json:"id,omitempty"`
	Result any    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
	Event  string `json:"event,omitempty"`
	Data   any    `json:"data,omitempty"`
}

// Hub fans events out to the connected clients; it is an Emitter.
type Hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]chan wsMessage
}

// NewHub creates a hub.
func NewHub() *Hub { return &Hub{clients: map[*websocket.Conn]chan wsMessage{}} }

// Emit implements Emitter. Events are state snapshots: a client too slow to
// take one gets the next.
func (h *Hub) Emit(event string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.clients {
		select {
		case ch <- wsMessage{Event: event, Data: data}:
		default:
		}
	}
}

// Handler serves api's exported methods (the object Wails binds) over
// WebSocket, to local pages only.
func (h *Hub) Handler(api any) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"localhost:*", "127.0.0.1:*"}})
		if err != nil {
			return
		}
		c.SetReadLimit(64 << 20)
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		out := make(chan wsMessage, 256)
		h.mu.Lock()
		h.clients[c] = out
		h.mu.Unlock()
		defer func() {
			h.mu.Lock()
			delete(h.clients, c)
			h.mu.Unlock()
			cancel()
			c.CloseNow()
		}()
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case m := <-out:
					if err := wsjson.Write(ctx, c, m); err != nil {
						cancel()
						return
					}
				}
			}
		}()
		for {
			var req wsRequest
			if err := wsjson.Read(ctx, c, &req); err != nil {
				return
			}
			res, err := Dispatch(ctx, api, req.Method, req.Args)
			m := wsMessage{ID: req.ID, Result: res}
			if err != nil {
				m = wsMessage{ID: req.ID, Error: err.Error()}
			}
			select {
			case out <- m:
			case <-ctx.Done():
				return
			}
		}
	})
}
