// agentctl-ptyd runs inside a sandbox and holds agent and shell PTYs so they
// survive the `sbx exec` that attached to them.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/jorgenosberg/agentctl/internal/ptyd"
)

const usage = `usage:
  agentctl-ptyd attach NAME [--cwd DIR] [-- CMD...]   attach, creating the session with CMD (default $SHELL)
  agentctl-ptyd list [--json]
  agentctl-ptyd kill NAME
  agentctl-ptyd server [--socket PATH]                started on demand by attach
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	sock, err := ptyd.SocketPath()
	if err != nil {
		fatal(err)
	}
	args := os.Args[2:]
	switch os.Args[1] {
	case "server":
		fs := flag.NewFlagSet("server", flag.ExitOnError)
		fs.StringVar(&sock, "socket", sock, "unix socket path")
		fs.Parse(args)
		ln, err := ptyd.Listen(sock)
		if err != nil {
			fatal(err)
		}
		log.Printf("ptyd %d: listening on %s", ptyd.Version, sock)
		if err := ptyd.Serve(ln); err != nil {
			fatal(err)
		}
		log.Printf("ptyd: no sessions left, exiting")
	case "attach":
		os.Exit(attach(sock, args))
	case "list":
		fs := flag.NewFlagSet("list", flag.ExitOnError)
		asJSON := fs.Bool("json", false, "print JSON")
		fs.Parse(args)
		rep, err := ptyd.Call(sock, ptyd.Request{Op: "list"})
		if errors.Is(err, ptyd.ErrNoServer) {
			rep, err = ptyd.Reply{}, nil
		}
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			if rep.Sessions == nil {
				rep.Sessions = []ptyd.Info{}
			}
			json.NewEncoder(os.Stdout).Encode(rep.Sessions)
			return
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tSTATE\tPID\tCREATED\tCOMMAND")
		for _, s := range rep.Sessions {
			state := fmt.Sprintf("exited %d", s.Exit)
			if s.Alive {
				state = "detached"
				if s.Attached {
					state = "attached"
				}
			}
			fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\n", s.Name, state, s.Pid, s.Created.Format(time.DateTime), strings.Join(s.Argv, " "))
		}
		w.Flush()
	case "kill":
		if len(args) != 1 {
			fatal(errors.New("kill takes a session name"))
		}
		if _, err := ptyd.Call(sock, ptyd.Request{Op: "kill", Name: args[0]}); err != nil {
			fatal(err)
		}
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}

func attach(sock string, args []string) int {
	var argv []string
	for i, a := range args {
		if a == "--" {
			args, argv = args[:i], args[i+1:]
			break
		}
	}
	if len(args) == 0 {
		fatal(errors.New("attach needs a session name"))
	}
	name := args[0]
	fs := flag.NewFlagSet("attach", flag.ExitOnError)
	cwd := fs.String("cwd", "", "working directory for a new session (default: current)")
	fs.Parse(args[1:])
	if *cwd == "" {
		*cwd, _ = os.Getwd()
	}
	if len(argv) == 0 {
		sh := os.Getenv("SHELL")
		if sh == "" {
			sh = "bash"
		}
		argv = []string{sh}
	}
	code, err := ptyd.Attach(sock, ptyd.Request{Name: name, Argv: argv, Cwd: *cwd, Env: os.Environ()}, os.Stdin, os.Stdout)
	if errors.Is(err, ptyd.ErrDetached) {
		fmt.Fprintf(os.Stderr, "\r\n[%v]\r\n", err)
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "\r\nagentctl-ptyd: %v\r\n", err)
		return 1
	}
	return code
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "agentctl-ptyd:", err)
	os.Exit(1)
}
