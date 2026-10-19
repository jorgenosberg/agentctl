package ptyd

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"
)

// SocketPath is ~/.agentctl/ptyd.sock.
func SocketPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".agentctl", "ptyd.sock"), nil
}

// serverLock is held for the server's lifetime; a reference keeps the
// finalizer from closing it.
//
//lint:ignore U1000 never read, only kept alive
var serverLock *os.File

// Listen creates the server socket, removing a stale one. It first waits for
// any exiting server, so that server's cleanup can't remove the new socket.
func Listen(sock string) (*net.UnixListener, error) {
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(sock+".server", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		lock.Close()
		return nil, err
	}
	if c, err := net.Dial("unix", sock); err == nil {
		c.Close()
		lock.Close()
		return nil, fmt.Errorf("ptyd: server already running on %s", sock)
	}
	os.Remove(sock)
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		lock.Close()
		return nil, err
	}
	serverLock = lock
	return ln, nil
}

// Dial connects to the server, starting it with `self server` if it isn't
// running. The server is setsid'd so it outlives this client and sbx exec.
func Dial(sock string, start bool) (net.Conn, error) {
	c, err := net.Dial("unix", sock)
	if err == nil || !start {
		return c, err
	}
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		return nil, err
	}
	// Serialize startup so two clients don't race to start a server.
	lock, err := os.OpenFile(sock+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return nil, err
	}
	if c, err := net.Dial("unix", sock); err == nil {
		return c, nil
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	logf, err := os.OpenFile(filepath.Join(filepath.Dir(sock), "ptyd.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	defer logf.Close()
	cmd := exec.Command(self, "server", "--socket", sock)
	cmd.Stdout, cmd.Stderr = logf, logf
	cmd.Dir = "/"
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("ptyd: start server: %w", err)
	}
	go cmd.Wait()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if c, err := net.Dial("unix", sock); err == nil {
			return c, nil
		}
	}
	return nil, errors.New("ptyd: server didn't start; see ~/.agentctl/ptyd.log")
}

// ErrNoServer means no server is listening, so there are no sessions.
var ErrNoServer = errors.New("ptyd: server not running")

// Call sends a list or kill request and returns the reply.
func Call(sock string, req Request) (Reply, error) {
	c, err := Dial(sock, false)
	if err != nil {
		return Reply{}, fmt.Errorf("%w: %v", ErrNoServer, err)
	}
	defer c.Close()
	req.Version = Version
	if err := writeJSON(c, req); err != nil {
		return Reply{}, err
	}
	var rep Reply
	if err := readJSON(bufio.NewReader(c), &rep); err != nil {
		return Reply{}, err
	}
	if rep.Error != "" {
		return rep, errors.New(rep.Error)
	}
	return rep, nil
}

// ErrDetached means another client took the session over.
var ErrDetached = errors.New("detached")

// Attach bridges stdin/stdout to the named session, creating it with req.Argv
// if needed. It returns the program's exit code once it exits.
func Attach(sock string, req Request, stdin *os.File, stdout io.Writer) (int, error) {
	c, err := Dial(sock, true)
	if err != nil {
		return 0, err
	}
	defer c.Close()
	tty := isTerminal(stdin)
	if tty {
		if ws, err := pty.GetsizeFull(stdin); err == nil {
			req.Cols, req.Rows = ws.Cols, ws.Rows
		}
	}
	req.Version, req.Op = Version, "attach"
	if err := writeJSON(c, req); err != nil {
		return 0, err
	}
	r := bufio.NewReader(c)
	var rep Reply
	if err := readJSON(r, &rep); err != nil {
		return 0, err
	}
	if rep.Error != "" {
		return 0, errors.New(rep.Error)
	}
	if tty {
		restore, err := makeRaw(stdin)
		if err != nil {
			return 0, err
		}
		defer restore()
	}

	var wmu sync.Mutex
	send := func(typ byte, p []byte) error {
		wmu.Lock()
		defer wmu.Unlock()
		return writeFrame(c, typ, p)
	}
	if tty {
		winch := make(chan os.Signal, 1)
		signal.Notify(winch, syscall.SIGWINCH)
		defer signal.Stop(winch)
		go func() {
			for range winch {
				if ws, err := pty.GetsizeFull(stdin); err == nil {
					send(frameResize, resizePayload(ws.Cols, ws.Rows))
				}
			}
		}()
	}
	go func() {
		buf := make([]byte, 32<<10)
		for {
			n, err := stdin.Read(buf)
			if n > 0 && send(frameData, buf[:n]) != nil {
				return
			}
			if err != nil {
				// Stdin closed: leave the session running and detach.
				c.(*net.UnixConn).CloseWrite()
				return
			}
		}
	}()

	for {
		typ, p, err := readFrame(r)
		if err != nil {
			return 0, fmt.Errorf("ptyd: connection lost: %w", err)
		}
		switch typ {
		case frameData:
			if _, err := stdout.Write(p); err != nil {
				return 0, err
			}
		case frameExit:
			if len(p) == 4 {
				return int(int32(binary.BigEndian.Uint32(p))), nil
			}
			return 0, nil
		case frameDetach:
			return 0, fmt.Errorf("%w: %s", ErrDetached, p)
		}
	}
}
