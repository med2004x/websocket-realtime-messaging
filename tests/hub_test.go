package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/med2004x/websocket-realtime-messaging/src/app"
	"github.com/rs/zerolog"
)

func TestWebsocketRejectsUnauthorizedHandshake(t *testing.T) {
	server := httptest.NewServer(app.NewServer(app.NewHub(), zerolog.Nop(), "expected-token").Handler())
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?tenant_id=tenant-atlas&channel=ops&token=wrong"
	_, response, err := websocket.DefaultDialer.Dial(url, nil)
	if err == nil {
		t.Fatalf("expected unauthorized dial to fail")
	}
	if response == nil || response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %#v", http.StatusUnauthorized, response)
	}
}

func TestHubFansOutMessagesWithinSameRoom(t *testing.T) {
	server := httptest.NewServer(app.NewServer(app.NewHub(), zerolog.Nop(), "shared-demo-token").Handler())
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?tenant_id=tenant-atlas&channel=ops&token=shared-demo-token"
	firstConn, _, firstErr := websocket.DefaultDialer.Dial(url, nil)
	if firstErr != nil {
		t.Fatalf("dial first connection: %v", firstErr)
	}
	defer firstConn.Close()

	secondConn, _, secondErr := websocket.DefaultDialer.Dial(url, nil)
	if secondErr != nil {
		t.Fatalf("dial second connection: %v", secondErr)
	}
	defer secondConn.Close()

	if err := firstConn.WriteMessage(websocket.TextMessage, []byte(`{"body":"hello"}`)); err != nil {
		t.Fatalf("write message: %v", err)
	}
	_ = secondConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, payload, readErr := secondConn.ReadMessage()
	if readErr != nil {
		t.Fatalf("read message: %v", readErr)
	}
	if string(payload) != `{"body":"hello"}` {
		t.Fatalf("unexpected payload: %s", string(payload))
	}
}
