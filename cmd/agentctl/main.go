package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/jorgenosberg/agentctl/internal/agentcfg"
	"github.com/jorgenosberg/agentctl/internal/agentsbx"
	"github.com/jorgenosberg/agentctl/internal/sbx"
	"github.com/jorgenosberg/agentctl/internal/state"
)

func main() {
	client := sbx.New()
	creator := agentsbx.New()
	cfg := agentcfg.New()
	syncSkills := func(ctx context.Context, name, agent string) error {
		skills, err := cfg.Skills(ctx, agent)
		if err != nil {
			return err
		}
		if err := client.InstallSkills(ctx, name, skills.Dir, skills.Names(), skills.WriteTar); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "agentctl: copied %d skills to ~/%s\n", len(skills.Skills), skills.Dir)
		return nil
	}
	var spec agentsbx.Spec
	newCmd := &cobra.Command{
		Use:   "new PROFILE AGENT OWNER/REPO",
		Short: "Create a workspace sandbox with agentsbx and attach to its agent",
		Long:  "Create a workspace sandbox with agentsbx and attach to its agent. Reattaches if it already exists.",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			spec.Profile, spec.Agent, spec.Repo = args[0], args[1], args[2]
			name, err := creator.Name(cmd.Context(), spec)
			if err != nil {
				return err
			}
			argv := creator.CreateArgs(spec)
			create := exec.CommandContext(cmd.Context(), argv[0], argv[1:]...)
			create.Stdin, create.Stdout, create.Stderr = os.Stdin, os.Stdout, os.Stderr
			if err := create.Run(); err != nil {
				return fmt.Errorf("agentsbx: %w", err)
			}
			if err := syncSkills(cmd.Context(), name, spec.Agent); err != nil {
				fmt.Fprintln(os.Stderr, "agentctl: skills:", err)
			}
			agent, err := client.AgentCommand(cmd.Context(), name)
			if err != nil {
				return err
			}
			if err := client.EnsurePtyd(cmd.Context(), name); err != nil {
				return err
			}
			return attachAgent(client, name, agent)
		},
	}
	newCmd.Flags().StringVarP(&spec.Branch, "branch", "b", "", "branch to create or check out after cloning")
	newCmd.Flags().StringVarP(&spec.Workspace, "workspace", "w", "", "workspace name (defaults to the branch name)")

	root := &cobra.Command{
		Use:           "agentctl",
		Short:         "Run AI agent sessions in Docker Sandboxes",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(
		newCmd,
		&cobra.Command{
			Use:   "ls",
			Short: "List workspaces",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				list, err := creator.List(cmd.Context())
				if err != nil {
					return err
				}
				w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
				fmt.Fprintln(w, "NAME\tPROFILE\tAGENT\tREPO\tBRANCH\tSTATUS\tLAST USED")
				for _, s := range list {
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", s.Name, s.Profile, s.Agent, s.Repo, s.Branch, s.Status, s.LastUsedAt)
				}
				return w.Flush()
			},
		},
		&cobra.Command{
			Use:   "skills NAME",
			Short: "Copy the skills agentcfg enables for the workspace's agent into its sandbox",
			Long:  "Copy the skills agentcfg enables for the workspace's agent into its sandbox, replacing the last copy. Starts the sandbox if it's stopped.",
			Args:  nameArgs(cobra.ExactArgs(1)),
			RunE: func(cmd *cobra.Command, args []string) error {
				list, err := creator.List(cmd.Context())
				if err != nil {
					return err
				}
				for _, w := range list {
					if w.Name == args[0] {
						return syncSkills(cmd.Context(), w.Name, w.Agent)
					}
				}
				return fmt.Errorf("no workspace named %s", args[0])
			},
		},
		&cobra.Command{
			Use:   "stop NAME",
			Short: "Stop a workspace's sandbox; attach starts it again, resuming a Claude conversation",
			Args:  nameArgs(cobra.ExactArgs(1)),
			RunE: func(cmd *cobra.Command, args []string) error {
				return client.Stop(cmd.Context(), args[0])
			},
		},
		&cobra.Command{
			Use:   "rm NAME",
			Short: "Archive a workspace: remove its sandbox, clone, and GitHub secret",
			Args:  nameArgs(cobra.ExactArgs(1)),
			RunE: func(_ *cobra.Command, args []string) error {
				// agentsbx rm asks for confirmation through sbx.
				return execve([]string{creator.Bin, "rm", args[0]})
			},
		},
		&cobra.Command{
			Use:   "attach NAME [-- AGENT_ARGS...]",
			Short: "Attach to a sandbox's agent, starting it if needed",
			Long:  "Attach to the agent's ptyd session in the sandbox. AGENT_ARGS only apply when the session is created.",
			Args:  nameArgs(cobra.MinimumNArgs(1)),
			RunE: func(cmd *cobra.Command, args []string) error {
				agent, err := client.AgentCommand(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				if err := client.EnsurePtyd(cmd.Context(), args[0]); err != nil {
					return err
				}
				return attachAgent(client, args[0], append(agent, args[1:]...))
			},
		},
		&cobra.Command{
			Use:   "shell NAME",
			Short: "Open a shell inside a sandbox",
			Args:  nameArgs(cobra.ExactArgs(1)),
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

// nameArgs checks the arg count, then that the first arg is a valid sandbox name.
func nameArgs(count cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := count(cmd, args); err != nil {
			return err
		}
		return sbx.CheckName(args[0])
	}
}

// attachAgent attaches to the main agent session, with the same conversation
// the app starts or resumes there.
func attachAgent(client *sbx.Client, name string, agent []string) error {
	path, err := state.Path()
	if err != nil {
		return err
	}
	store, err := state.Open(path)
	if err != nil {
		return err
	}
	conv, err := store.Conversation(name, "agent")
	store.Close()
	if err != nil {
		return err
	}
	return execve(client.PtydArgs(name, "agent", sbx.WithConversation(agent, conv)...))
}

// execve replaces this process so the terminal belongs to sbx.
func execve(argv []string) error {
	bin, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}
	return syscall.Exec(bin, argv, os.Environ())
}
