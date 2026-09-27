package term

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestSessionOverWebSocket(t *testing.T) {
	m, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown()

	s, err := m.Open([]string{"cat"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, _, err := websocket.Dial(ctx, strings.Replace(m.URL(s.ID), m.token, "wrong", 1), nil); err == nil {
		t.Fatal("dial with wrong token succeeded")
	}

	conn, _, err := websocket.Dial(ctx, m.URL(s.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()

	if err := conn.Write(ctx, websocket.MessageBinary, []byte("ping\n")); err != nil {
		t.Fatal(err)
	}
	var got strings.Builder
	for !strings.Contains(got.String(), "ping") {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("read: %v (got %q)", err, got.String())
		}
		got.Write(data)
	}
}
