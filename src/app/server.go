package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
)

type Server struct {
	hub       *Hub
	logger    zerolog.Logger
	authToken string
	upgrader  websocket.Upgrader
}

func NewServer(hub *Hub, logger zerolog.Logger, authToken string) *Server {
	return &Server{
		hub:       hub,
		logger:    logger,
		authToken: authToken,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(_ *http.Request) bool { return true },
		},
	}
}

func (server *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", server.handleHealth)
	mux.HandleFunc("GET /channels", server.handleChannels)
	mux.HandleFunc("GET /ws", server.handleWebsocket)
	return mux
}

func (server *Server) handleHealth(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"service": "websocket-realtime-messaging", "status": "ok"})
}

func (server *Server) handleChannels(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"rooms": server.hub.RoomCounts()})
}

func (server *Server) handleWebsocket(response http.ResponseWriter, request *http.Request) {
	if request.URL.Query().Get("token") != server.authToken {
		http.Error(response, "unauthorized", http.StatusUnauthorized)
		return
	}
	tenantID := strings.TrimSpace(request.URL.Query().Get("tenant_id"))
	channel := strings.TrimSpace(request.URL.Query().Get("channel"))
	if tenantID == "" || channel == "" {
		http.Error(response, "missing tenant or channel", http.StatusBadRequest)
		return
	}
	room := tenantID + ":" + channel
	conn, err := server.upgrader.Upgrade(response, request, nil)
	if err != nil {
		return
	}
	server.hub.Register(room, conn)
	defer func() {
		server.hub.Unregister(room, conn)
		_ = conn.Close()
	}()

	for {
		_, payload, readErr := conn.ReadMessage()
		if readErr != nil {
			return
		}
		server.hub.Broadcast(room, payload, conn)
	}
}

func NewLogger(level string) (zerolog.Logger, error) {
	parsedLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		return zerolog.Logger{}, fmt.Errorf("parse log level %s: %w", level, err)
	}
	zerolog.SetGlobalLevel(parsedLevel)
	return zerolog.New(os.Stdout).With().Timestamp().Logger(), nil
}

func writeJSON(response http.ResponseWriter, statusCode int, payload any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(statusCode)
	_, _ = response.Write(mustMarshal(payload))
}

func mustMarshal(payload any) []byte {
	data, _ := json.Marshal(payload)
	return data
}
