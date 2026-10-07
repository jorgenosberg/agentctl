package ptyd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
)

const scrollback = 256 << 10

// Session is one program on a PTY. It knows nothing about sockets, so a
// multiplexed transport can reuse it.
type Session struct {
	Name    string
	Argv    []string
	Created time.Time

	cmd  *exec.Cmd
	pty  *os.File
	done chan struct{}

	mu   sync.Mutex
	buf  []byte
	sub  *Sub
	size pty.Winsize // last size a client asked for
	exit int
}

// Sub receives a session's output until C closes. Reason says why it closed
// if the session is still running.
type Sub struct {
	C      chan []byte
	Reason string
}

// Start runs argv on a new PTY. env is the client's environment; the terminal
// variables are overridden since xterm.js is the real terminal.
func Start(name string, argv []string, cwd string, env []string, cols, rows uint16) (*Session, error) {
	if len(argv) == 0 {
		return nil, errors.New("ptyd: empty argv")
	}
	env = sessionEnv(env)
	bin, err := lookPath(argv[0], env)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(bin, argv[1:]...)
	cmd.Args[0] = argv[0]
	cmd.Dir, cmd.Env = cwd, env
	if cols == 0 || rows == 0 {
		cols, rows = 120, 32
	}
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: cols, Rows: rows})
	if err != nil {
		return nil, fmt.Errorf("ptyd: start %s: %w", argv[0], err)
	}
	s := &Session{Name: name, Argv: argv, Created: time.Now(), cmd: cmd, pty: f, done: make(chan struct{})}
	s.size = pty.Winsize{Cols: cols, Rows: rows}
	go s.pump()
	return s, nil
}

func sessionEnv(env []string) []string {
	out := make([]string, 0, len(env)+3)
	hasLang := false
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "TERM", "COLORTERM", "TMUX", "TMUX_PANE":
			continue
		case "LANG", "LC_ALL":
			hasLang = true
		}
		out = append(out, kv)
	}
	out = append(out, "TERM=xterm-256color", "COLORTERM=truecolor")
	// sbx exec sets no locale; without one, shells mangle non-ASCII input.
	if !hasLang {
		out = append(out, "LANG=C.UTF-8")
	}
	return out
}

// lookPath resolves name against the session's PATH, not the server's.
func lookPath(name string, env []string) (string, error) {
	if strings.Contains(name, "/") {
		return name, nil
	}
	path := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "PATH="); ok {
			path = v
		}
	}
	for _, dir := range filepath.SplitList(path) {
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", fmt.Errorf("ptyd: %s not found in PATH", name)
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
				case s.sub.C <- p:
				default:
					s.dropLocked("client too slow")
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
	s.pty.Close()
	s.exit = s.cmd.ProcessState.ExitCode()
	if s.sub != nil {
		close(s.sub.C)
		s.sub = nil
	}
	// Under the lock so Attach can't subscribe after the final close.
	close(s.done)
	s.mu.Unlock()
}

func (s *Session) dropLocked(reason string) {
	s.sub.Reason = reason
	close(s.sub.C)
	s.sub = nil
}

// Attach subscribes to output, detaching the previous subscriber, and
// returns what to replay first. If the session has exited, C is closed.
func (s *Session) Attach() ([]byte, *Sub) {
	sub := &Sub{C: make(chan []byte, 1024)}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sub != nil {
		s.dropLocked("attached elsewhere")
	}
	backlog := append([]byte(nil), s.buf...)
	select {
	case <-s.done:
		close(sub.C)
	default:
		s.sub = sub
	}
	return backlog, sub
}

// Detach unsubscribes sub if it's still the current subscriber.
func (s *Session) Detach(sub *Sub) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sub == sub {
		s.dropLocked("detached")
	}
}

func (s *Session) Write(p []byte) error {
	_, err := s.pty.Write(p)
	return err
}

func (s *Session) Resize(cols, rows uint16) error {
	if cols == 0 || rows == 0 {
		return nil
	}
	// Under the lock so it can't race Kill closing the PTY.
	s.mu.Lock()
	defer s.mu.Unlock()
	s.size = pty.Winsize{Cols: cols, Rows: rows}
	return pty.Setsize(s.pty, &s.size)
}

// redrawDelay separates the two resizes of a nudge so the program sees a real
// size change instead of reading the final size twice.
const redrawDelay = 50 * time.Millisecond

// Redraw makes the program repaint at cols x rows. The kernel only sends
// SIGWINCH when the size changes, so an unchanged size is nudged by one row.
func (s *Session) Redraw(cols, rows uint16) error {
	s.mu.Lock()
	cur := s.size
	s.mu.Unlock()
	if cols == 0 || rows == 0 {
		cols, rows = cur.Cols, cur.Rows
	}
	if cur.Cols != cols || cur.Rows != rows {
		return s.Resize(cols, rows)
	}
	if rows < 2 {
		return nil
	}
	s.mu.Lock()
	err := pty.Setsize(s.pty, &pty.Winsize{Cols: cols, Rows: rows - 1})
	s.mu.Unlock()
	if err != nil {
		return err
	}
	time.Sleep(redrawDelay)
	// Restore the latest size, in case the client resized during the nudge.
	s.mu.Lock()
	defer s.mu.Unlock()
	return pty.Setsize(s.pty, &s.size)
}

func (s *Session) Done() <-chan struct{} { return s.done }

func (s *Session) Info() Info {
	i := Info{Name: s.Name, Argv: s.Argv, Pid: s.cmd.Process.Pid, Created: s.Created}
	s.mu.Lock()
	i.Attached = s.sub != nil
	s.mu.Unlock()
	select {
	case <-s.done:
		i.Exit = s.ExitCode()
	default:
		i.Alive = true
	}
	return i
}

func (s *Session) ExitCode() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exit
}

// Kill ends the program. pump sees the PTY close and reaps it.
func (s *Session) Kill() {
	s.cmd.Process.Kill()
	s.mu.Lock()
	s.pty.Close()
	s.mu.Unlock()
}
