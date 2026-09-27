package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/jorgenosberg/agentctl/internal/sbx"
)

func main() {
	client := sbx.New()
	root := &cobra.Command{
		Use:           "agentctl",
		Short:         "Run AI agent sessions in Docker Sandboxes",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(
		&cobra.Command{
			Use:   "ls",
			Short: "List sandboxes",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				list, err := client.List(cmd.Context())
				if err != nil {
					return err
				}
				w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
				fmt.Fprintln(w, "NAME\tAGENT\tSTATUS\tLAST USED")
				for _, s := range list {
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", s.Name, s.Agent, s.Status, s.LastUsedAt)
				}
				return w.Flush()
			},
		},
		&cobra.Command{
			Use:   "attach NAME [-- AGENT_ARGS...]",
			Short: "Attach to a sandbox's agent, starting it if needed",
			Long:  "Attach to the agent's tmux session in the sandbox. AGENT_ARGS only apply when the session is created.",
			Args:  cobra.MinimumNArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				agent, err := client.AgentCommand(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				return execve(client.TmuxArgs(args[0], "agent", append(agent, args[1:]...)...))
			},
		},
		&cobra.Command{
			Use:   "shell NAME",
			Short: "Open a shell inside a sandbox",
			Args:  cobra.ExactArgs(1),
			RunE: func(_ *cobra.Command, args []string) error {
				return execve(client.ExecArgs(args[0], "bash"))
			},
		},
	)
	if err := root.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "agentctl:", err)
		os.Exit(1)
	}
}

// execve replaces this process so the terminal belongs to sbx.
func execve(argv []string) error {
	bin, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}
	return syscall.Exec(bin, argv, os.Environ())
}
