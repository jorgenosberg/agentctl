package ptyd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func waitFor(t *testing.T, out *syncBuf, want string) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if strings.Contains(out.String(), want) {
			return
		}
	}
	t.Fatalf("output never contained %q; got %q", want, out.String())
}

func TestAttachReplayKill(t *testing.T) {
	dir, err := os.MkdirTemp("", "ptyd")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	sock := filepath.Join(dir, "s")
	ln, err := Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	served := make(chan error, 1)
	go func() { served <- Serve(ln) }()

	req := Request{Name: "t", Argv: []string{"sh", "-c", "echo hello-$FOO; exec cat"}, Env: append(os.Environ(), "FOO=bar")}
	attach := func() (*syncBuf, *os.File, chan error) {
		in, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		out := &syncBuf{}
		done := make(chan error, 1)
		go func() {
			_, err := Attach(sock, req, in, out)
			done <- err
		}()
		return out, w, done
	}

	out, w, done := attach()
	waitFor(t, out, "hello-bar")
	w.WriteString("typed\n")
	waitFor(t, out, "typed")
	w.Close()
	if err := <-done; !errors.Is(err, ErrDetached) {
		t.Fatalf("closing stdin: got %v, want ErrDetached", err)
	}

	out, w, done = attach()
	defer w.Close()
	waitFor(t, out, "hello-bar")
	waitFor(t, out, "typed")

	rep, err := Call(sock, Request{Op: "list"})
	if err != nil || len(rep.Sessions) != 1 || !rep.Sessions[0].Alive || !rep.Sessions[0].Attached {
		t.Fatalf("list: %+v, %v", rep, err)
	}
	if _, err := Call(sock, Request{Op: "kill", Name: "t"}); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("attach after kill: %v", err)
	}
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("serve: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server didn't exit after its last session")
	}
}
