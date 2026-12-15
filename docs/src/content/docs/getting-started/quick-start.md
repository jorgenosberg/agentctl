---
title: Quick start
description: Create one workspace from the app or CLI, then reconnect to its main agent.
---

Complete [Installation](../installation/) first. Choose one path below. Both use the same workspace.

:::caution[Before creating a sandbox]
`octocat/hello-world` is illustrative. Use a test repository you own for every write operation. Check the `demo` profile's token scope. Review enabled skill directories, including hidden files. Agentctl copies them into the sandbox automatically.
:::

## In the app

1. Choose **New workspace** (+). Select profile `demo` and agent `claude`.
2. Enter your test repository in place of `octocat/hello-world`. Set **Branch** to `docs/example` and **Workspace** to `example`.
3. Choose **Create**. Answer any token command prompt in the terminal. Agentsbx clones from GitHub and checks out the branch, creating it from the default branch if needed.
4. When the tab switches to Claude, press **Control + backtick** to open a shell. Run `git branch --show-current` and check for `docs/example`.

## From the CLI

In the terminal where you added the CLI to PATH, enter your own repository when prompted.

```sh
printf 'Your test repository (owner/repo): '
read -r repo
agentctl new demo claude "$repo" -b docs/example -w example
```

In a second terminal with Agentctl on PATH, find the name in the first column. The example would be `demo-claude-hello-world-example`. Use the actual name for your clone.

```sh
agentctl ls
printf 'Workspace name: '
read -r workspace
agentctl attach "$workspace"
```

Attaching takes control from the previous client. To inspect files without taking over, use `agentctl shell "$workspace"` for a separate Bash process.

## Come back later

Close the main tab and select the workspace in the sidebar to reattach. Leave the VM running to keep processes alive. [Check what survives each action](../../reference/sessions/) before stopping or archiving.
