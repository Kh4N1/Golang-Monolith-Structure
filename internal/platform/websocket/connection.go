package websocket

import (
	"net"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
)

// HandleConnection upgrades the HTTP request to a WebSocket connection and
// registers the client with the hub.
func (h *Hub) HandleConnection(w http.ResponseWriter, r *http.Request, info ClientInfo) error {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  h.config.ReadBufferSize,
		WriteBufferSize: h.config.WriteBufferSize,
		CheckOrigin: func(r *http.Request) bool {
			// Allow all origins by default. In production, this should be restricted via middleware.
			return true
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return err
	}

	client := NewClient(h, conn, info.UserID, info.Username, info.Email, info.IsGuest, info.SessionID)
	client.IPAddress = clientIPFromRequest(r)
	client.UserAgent = r.UserAgent()

	h.Register(client)

	// Start client pumps
	go client.WritePump()
	go client.ReadPump()

	return nil
}

func clientIPFromRequest(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
