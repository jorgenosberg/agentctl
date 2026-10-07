package ptyd

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"sort"
	"sync"
	"time"
)

// idleCheck is how often the accept loop checks whether it can exit.
const idleCheck = time.Second

type Server struct {
	mu       sync.Mutex
	sessions map[string]*Session
	conns    int
}

// Serve accepts clients until the last session ends with no client
// connected. The idle check runs between accepts, so a client can't be
// accepted by a server that has decided to exit.
func Serve(ln *net.UnixListener) error {
	defer ln.Close()
	srv := &Server{sessions: map[string]*Session{}}
	for {
		ln.SetDeadline(time.Now().Add(idleCheck))
		conn, err := ln.Accept()
		if errors.Is(err, os.ErrDeadlineExceeded) {
			if srv.idle() {
				return nil
			}
			continue
		}
		if err != nil {
			return err
		}
		srv.mu.Lock()
		srv.conns++
		srv.mu.Unlock()
		go func() {
			defer srv.release()
			defer conn.Close()
			if err := srv.handle(conn); err != nil {
				log.Printf("ptyd: %v", err)
			}
		}()
	}
}

func (srv *Server) idle() bool {
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if srv.conns > 0 {
		return false
	}
	for _, s := range srv.sessions {
		select {
		case <-s.Done():
		default:
			return false
		}
	}
	return true
}

func (srv *Server) release() {
	srv.mu.Lock()
	srv.conns--
	srv.mu.Unlock()
}

func (srv *Server) handle(conn net.Conn) error {
	r := bufio.NewReader(conn)
	var req Request
	if err := readJSON(r, &req); err != nil {
		return fmt.Errorf("read request: %w", err)
	}
	// list and kill stay compatible so a new client can clean up an old server.
	if req.Version != Version && req.Op == "attach" {
		return writeJSON(conn, Reply{Error: fmt.Sprintf("server is version %d, client is %d; kill its sessions with agentctl-ptyd kill and it exits", Version, req.Version)})
	}
	switch req.Op {
	case "list":
		return writeJSON(conn, Reply{Sessions: srv.list()})
	case "kill":
		srv.mu.Lock()
		s, ok := srv.sessions[req.Name]
		delete(srv.sessions, req.Name)
		srv.mu.Unlock()
		if !ok {
			return writeJSON(conn, Reply{Error: "no session " + req.Name})
		}
		s.Kill()
		return writeJSON(conn, Reply{})
	case "attach":
		return srv.attach(conn, r, req)
	}
	return writeJSON(conn, Reply{Error: "unknown op " + req.Op})
}

func (srv *Server) list() []Info {
	srv.mu.Lock()
	infos := make([]Info, 0, len(srv.sessions))
	for _, s := range srv.sessions {
		infos = append(infos, s.Info())
	}
	srv.mu.Unlock()
	sort.Slice(infos, func(i, j int) bool { return infos[i].Created.Before(infos[j].Created) })
	return infos
}

// session returns the named session, starting it if it's missing or has
// exited, like a tmux session that ends with its program.
func (srv *Server) session(req Request) (*Session, bool, error) {
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if s, ok := srv.sessions[req.Name]; ok {
		select {
		case <-s.Done():
		default:
			return s, false, nil
		}
	}
	s, err := Start(req.Name, req.Argv, req.Cwd, req.Env, req.Cols, req.Rows)
	if err != nil {
		return nil, false, err
	}
	srv.sessions[req.Name] = s
	return s, true, nil
}

func (srv *Server) attach(conn net.Conn, r *bufio.Reader, req Request) error {
	if req.Name == "" {
		return writeJSON(conn, Reply{Error: "attach needs a session name"})
	}
	s, created, err := srv.session(req)
	if err != nil {
		return writeJSON(conn, Reply{Error: err.Error()})
	}
	if err := writeJSON(conn, Reply{Created: created}); err != nil {
		return err
	}
	backlog, sub := s.Attach()
	defer s.Detach(sub)
	go readInput(s, r, func() { s.Detach(sub) })

	if len(backlog) > 0 {
		if err := writeFrame(conn, frameData, backlog); err != nil {
			return err
		}
	}
	if !created {
		go s.Redraw(req.Cols, req.Rows)
	}
	for p := range sub.C {
		if err := writeFrame(conn, frameData, p); err != nil {
			return err
		}
	}
	select {
	case <-s.Done():
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(int32(s.ExitCode())))
		return writeFrame(conn, frameExit, b[:])
	default:
		return writeFrame(conn, frameDetach, []byte(sub.Reason))
	}
}

func readInput(s *Session, r *bufio.Reader, gone func()) {
	defer gone()
	for {
		typ, p, err := readFrame(r)
		if err != nil {
			return
		}
		switch typ {
		case frameData:
			if s.Write(p) != nil {
				return
			}
		case frameResize:
			if len(p) == 4 {
				s.Resize(binary.BigEndian.Uint16(p[0:2]), binary.BigEndian.Uint16(p[2:4]))
			}
		}
	}
}
