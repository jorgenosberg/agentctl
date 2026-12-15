---
title: Sessions and shortcuts
description: Find out which sessions survive a disconnect and when to save work.
---

## Before you leave

Save unsaved buffers before ending a process. **Commit and push every change you need before archiving.** Even local commits disappear with the clone.

| Action | Processes and tabs | Files and recovery |
| --- | --- | --- |
| Detach or lose the client | The session keeps running in the VM. | Reattach to the same clone. |
| Close main tab | Removes the tab and detaches the agent. | Select the workspace to return. |
| Close extra agent or shell tab | Ends its attached session and forgets its conversation ID. | Saved files remain. Save buffers first. |
| Quit the app | Detaches sessions and saves the layout. | Running VMs keep working. Reopen the app to reconnect. |
| Stop | Shuts down the VM and ends all processes. | The clone and saved tabs remain. Save buffers first. |
| Archive | After confirmation, removes the VM, its scoped GitHub secret and workspace record. | Deletes the clone and local workspace state. Push first. |

The CLI equivalents for stop and archive are `agentctl stop NAME` and `agentctl rm NAME`. Check the name with `agentctl ls` first.

## Reconnect or restart

Agentctl installs `agentctl-ptyd` in the guest's `~/.local/bin`. It owns the app's agent and shell processes. A new client takes over the session and gets up to 256 KiB of recent output. The app and `agentctl attach NAME` share the main session. Extra attach arguments apply only at session creation. The CLI's `agentctl shell NAME` runs Bash directly outside this restore mechanism.

At launch the app reconnects tabs in running VMs. Other tabs wait until you select their workspace. If a process ended, reopening starts a new one.

- **Claude** uses the session's saved conversation ID. A matching transcript in the sandbox selects `--resume`. Without one, Claude starts with `--session-id`.
- **Codex** starts fresh after process exit. A live reconnect preserves the running process.
- **Shell tabs** start fresh after exit. Saved files remain after a stop.

The app and CLI share the SQLite database at `~/Library/Application Support/agentctl/state.db`. It stores tab layout and conversation IDs. Transcripts and repository files live in the sandbox.

## Keyboard controls

| Keys | Action |
| --- | --- |
| Command + T | Open another agent |
| Control + backtick | Open a shell |
| Command + W | Close the active tab |
| Command + 1 through 9 | Select a visible tab by position |
| Command + click | Open an HTTP or HTTPS link |

The app allows five workspaces per repo group and five tabs per workspace. Sandbox programs can write to the host clipboard via OSC 52. Check pasted commands before running them.
