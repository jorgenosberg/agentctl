package term

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func originOpts(origin string) *websocket.DialOptions {
	return &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}}
}

func TestExitedSessionClosesOnAttach(t *testing.T) {
	m, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown()

	s, err := m.Open([]string{"sh", "-c", "echo bye; exit 3"})
	if err != nil {
		t.Fatal(err)
	}
	<-s.done
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, m.URL(s.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var exit string
	for {
		typ, data, err := conn.Read(ctx)
		if err == nil {
			if typ == websocket.MessageText {
				exit = string(data)
			}
			continue
		}
		if websocket.CloseStatus(err) != websocket.StatusNormalClosure {
			t.Fatalf("want normal closure after exit, got %v", err)
		}
		if exit != `{"type":"exit","code":3}` {
			t.Fatalf("exit frame: got %q", exit)
		}
		return
	}
}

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

	for _, origin := range []string{"https://evil.example", "http://localhost:9245"} {
		if _, _, err := websocket.Dial(ctx, m.URL(s.ID), originOpts(origin)); err == nil {
			t.Fatalf("dial from foreign origin %s succeeded", origin)
		}
	}

	dev, _, err := websocket.Dial(ctx, m.URL(s.ID), originOpts("wails://localhost:9245"))
	if err != nil {
		t.Fatal(err)
	}
	dev.CloseNow()

	conn, _, err := websocket.Dial(ctx, m.URL(s.ID), originOpts("wails://localhost"))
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
