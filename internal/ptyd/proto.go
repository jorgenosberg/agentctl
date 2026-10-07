// Package ptyd holds PTY sessions inside a sandbox so they outlive the
// `sbx exec` that attached to them. Output passes through unchanged; a new
// client gets the last output replayed, then the program is nudged to redraw.
package ptyd

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// Version must match between client and server; a client from a newer
// install refuses to talk to an old server instead of misreading frames.
const Version = 1

// Frames are a type byte, a big-endian uint32 length, and the payload.
const (
	frameHello  = 'h' // JSON Request from the client, JSON Reply from the server
	frameData   = 'd'
	frameResize = 'r' // cols, rows as uint16
	frameExit   = 'x' // exit code as int32
	frameDetach = 'D' // reason as text
)

const maxFrame = 4 << 20

type Request struct {
	Version int      `json:"version"`
	Op      string   `json:"op"` // attach, list, kill
	Name    string   `json:"name,omitempty"`
	Argv    []string `json:"argv,omitempty"`
	Cwd     string   `json:"cwd,omitempty"`
	Env     []string `json:"env,omitempty"`
	Cols    uint16   `json:"cols,omitempty"`
	Rows    uint16   `json:"rows,omitempty"`
}

type Reply struct {
	Error    string `json:"error,omitempty"`
	Created  bool   `json:"created,omitempty"`
	Sessions []Info `json:"sessions,omitempty"`
}

type Info struct {
	Name     string    `json:"name"`
	Argv     []string  `json:"argv"`
	Pid      int       `json:"pid"`
	Alive    bool      `json:"alive"`
	Exit     int       `json:"exit"`
	Created  time.Time `json:"created"`
	Attached bool      `json:"attached"`
}

// writeFrame sends a frame in one Write so frames never interleave on a
// connection that has a single writer.
func writeFrame(w io.Writer, typ byte, p []byte) error {
	b := make([]byte, 5+len(p))
	b[0] = typ
	binary.BigEndian.PutUint32(b[1:5], uint32(len(p)))
	copy(b[5:], p)
	_, err := w.Write(b)
	return err
}

func readFrame(r *bufio.Reader) (byte, []byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(hdr[1:])
	if n > maxFrame {
		return 0, nil, fmt.Errorf("ptyd: frame of %d bytes", n)
	}
	p := make([]byte, n)
	if _, err := io.ReadFull(r, p); err != nil {
		return 0, nil, err
	}
	return hdr[0], p, nil
}

func writeJSON(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writeFrame(w, frameHello, b)
}

func readJSON(r *bufio.Reader, v any) error {
	typ, p, err := readFrame(r)
	if err != nil {
		return err
	}
	if typ != frameHello {
		return fmt.Errorf("ptyd: expected hello frame, got %q", typ)
	}
	return json.Unmarshal(p, v)
}

func resizePayload(cols, rows uint16) []byte {
	var b [4]byte
	binary.BigEndian.PutUint16(b[0:2], cols)
	binary.BigEndian.PutUint16(b[2:4], rows)
	return b[:]
}
