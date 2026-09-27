// Package term runs PTY sessions and serves them to the UI over a local
// WebSocket. Sessions outlive their WebSocket so agents keep running when a
// tab is closed or the page reloads; reconnecting replays recent output.
package term

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/creack/pty"
)

const scrollback = 256 << 10

type Manager struct {
	token string
	addr  string
	srv   *http.Server

	mu       sync.Mutex
	sessions map[string]*Session
}

// Listen starts the WebSocket server on a random loopback port.
func Listen() (*Manager, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	m := &Manager{
		token:    randomHex(16),
		addr:     ln.Addr().String(),
		sessions: map[string]*Session{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /term/{id}", m.serveWS)
	m.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go m.srv.Serve(ln)
	return m, nil
}

func (m *Manager) Open(argv []string) (*Session, error) {
	if len(argv) == 0 {
		return nil, errors.New("term: empty argv")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 120, Rows: 32})
	if err != nil {
		return nil, fmt.Errorf("term: start %s: %w", argv[0], err)
	}
	s := &Session{ID: randomHex(8), Argv: argv, cmd: cmd, pty: f, done: make(chan struct{})}
	m.mu.Lock()
	m.sessions[s.ID] = s
	m.mu.Unlock()
	go s.pump()
	return s, nil
}

func (m *Manager) URL(id string) string {
	return fmt.Sprintf("ws://%s/term/%s?token=%s", m.addr, id, m.token)
}

func (m *Manager) Close(id string) error {
	m.mu.Lock()
	s, ok := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("term: no session %s", id)
	}
	s.kill()
	return nil
}

func (m *Manager) Shutdown() {
	m.mu.Lock()
	sessions := m.sessions
	m.sessions = map[string]*Session{}
	m.mu.Unlock()
	for _, s := range sessions {
		s.kill()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	m.srv.Shutdown(ctx)
}

func (m *Manager) serveWS(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("token")), []byte(m.token)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	m.mu.Lock()
	s, ok := m.sessions[r.PathValue("id")]
	m.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	// wails://wails in the built app, wails://wails.localhost:<port> in `wails dev`.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"wails", "wails.localhost:*"},
	})
	if err != nil {
		log.Printf("term: accept %s (Origin %q): %v", s.ID, r.Header.Get("Origin"), err)
		return
	}
	s.attach(r.Context(), conn)
}

type Session struct {
	ID   string
	Argv []string

	cmd  *exec.Cmd
	pty  *os.File
	done chan struct{}

	mu   sync.Mutex
	buf  []byte
	sub  chan []byte
	exit int
}

func (s *Session) pump() {
	chunk := make([]byte, 32<<10)
	for {
		n, err := s.pty.Read(chunk)
		if n > 0 {
			p := append([]byte(nil), chunk[:n]...)
			s.mu.Lock()
			s.buf = append(s.buf, p...)
			if over := len(s.buf) - scrollback; over > 0 {
				s.buf = append(s.buf[:0], s.buf[over:]...)
			}
			if s.sub != nil {
				select {
				case s.sub <- p:
				default:
					// Slow client: drop it, it replays scrollback on reconnect.
					close(s.sub)
					s.sub = nil
				}
			}
			s.mu.Unlock()
		}
		if err != nil {
			break
		}
	}
	s.cmd.Wait()
	s.mu.Lock()
	s.exit = s.cmd.ProcessState.ExitCode()
	if s.sub != nil {
		close(s.sub)
		s.sub = nil
	}
	// Under the lock so attach can't subscribe after the final close.
	close(s.done)
	s.mu.Unlock()
}

// attach serves one client, replacing any existing one.
func (s *Session) attach(ctx context.Context, conn *websocket.Conn) {
	sub := make(chan []byte, 256)
	s.mu.Lock()
	if s.sub != nil {
		close(s.sub)
	}
	backlog := append([]byte(nil), s.buf...)
	select {
	case <-s.done:
		close(sub)
	default:
		s.sub = sub
	}
	s.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go s.readInput(ctx, conn, cancel)

	if len(backlog) > 0 && conn.Write(ctx, websocket.MessageBinary, backlog) != nil {
		return
	}
	for {
		select {
		case p, ok := <-sub:
			if !ok {
				select {
				case <-s.done:
					s.mu.Lock()
					msg, _ := json.Marshal(control{Type: "exit", Code: s.exit})
					s.mu.Unlock()
					conn.Write(ctx, websocket.MessageText, msg)
					conn.Close(websocket.StatusNormalClosure, "process exited")
				default:
					conn.Close(websocket.StatusGoingAway, "detached")
				}
				return
			}
			if conn.Write(ctx, websocket.MessageBinary, p) != nil {
				return
			}
		case <-ctx.Done():
			conn.CloseNow()
			return
		}
	}
}

// control is a JSON text frame: resize from the client, exit from the server.
type control struct {
	Type string `json:"type"`
	Cols uint16 `json:"cols,omitempty"`
	Rows uint16 `json:"rows,omitempty"`
	Code int    `json:"code"`
}

// readInput forwards binary frames to the PTY and handles JSON text frames as control messages.
func (s *Session) readInput(ctx context.Context, conn *websocket.Conn, cancel context.CancelFunc) {
	defer cancel()
	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		switch typ {
		case websocket.MessageBinary:
			if _, err := s.pty.Write(data); err != nil {
				return
			}
		case websocket.MessageText:
			var c control
			if json.Unmarshal(data, &c) == nil && c.Type == "resize" && c.Cols > 0 && c.Rows > 0 {
				pty.Setsize(s.pty, &pty.Winsize{Cols: c.Cols, Rows: c.Rows})
			}
		}
	}
}

func (s *Session) kill() {
	if s.cmd.Process != nil {
		s.cmd.Process.Kill()
	}
	s.pty.Close()
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
