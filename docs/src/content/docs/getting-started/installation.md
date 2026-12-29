---
title: Installation
description: Check the sandbox tools and build the desktop app or CLI on Apple Silicon.
---

## Dependency checklist

- Use macOS 12 or later on Apple Silicon. Both builds embed a Linux ARM64 session daemon. Linux is the guest, not a supported desktop host.
- Install Docker Sandboxes (`sbx`) and [Agentsbx](https://jorgenosberg.github.io/agentsbx/getting-started/installation/). Set up a [profile](https://jorgenosberg.github.io/agentsbx/getting-started/quick-start/#create-the-profile) called `demo` with a Git identity and a token command for a test repository you own. Limit the token to that repository.
- Install [Agentcfg](https://jorgenosberg.github.io/agentcfg/getting-started/installation/) and [add a target](https://jorgenosberg.github.io/agentcfg/reference/cli/agentcfg_target_add/) named `claude` or `codex`. Enable the skills you want to copy.
- Install Go 1.26 or later and Git. For the desktop app, also install Node.js 26 LTS, npm 11.20 or later and the Xcode command line tools.

Check that the commands resolve, the profile appears and the target has skills.

```sh
command -v sbx agentsbx agentcfg
agentsbx profiles
agentcfg status
```

[Fix missing tools or profiles](../../troubleshooting/setup/) before continuing.

## Get the source

```sh
git clone https://github.com/jorgenosberg/agentctl.git
cd agentctl
```

## Desktop app

Install the Wails CLI in the version `go.mod` uses, and check the macOS build tools.

```sh
go install "github.com/wailsapp/wails/v3/cmd/wails3@$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
"$(go env GOPATH)/bin/wails3" doctor
make app
open build/bin/agentctl.app
```

## Command line

Run these commands from the source directory. The CLI build uses Go and skips the frontend. Both Make targets build the daemon first.

```sh
make cli
export PATH="$PWD/bin:$PATH"
agentctl ls
```

The list comes from `agentsbx ls --json`. An empty list is normal before you [create your first workspace](../quick-start/). The PATH change lasts for this terminal session.
