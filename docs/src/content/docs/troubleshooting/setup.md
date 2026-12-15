---
title: Fix setup problems
description: Diagnose missing commands, empty profiles and skill copy errors.
---

## A command is missing

Finder gives the app a minimal PATH. Agentctl copies PATH from an interactive login shell using `$SHELL` (default `/bin/zsh`) with a five-second timeout. Check the same environment.

```sh
"${SHELL:-/bin/zsh}" -ilc 'command -v sbx agentsbx agentcfg'
```

Add missing binary directories to the login shell's PATH. Remove blocking prompts from startup files and restart the app. For a missing Agentctl CLI, repeat the [PATH step](../../getting-started/installation/#command-line).

## No profiles appear

Run `agentsbx profiles`. Check that [both profile files](https://jorgenosberg.github.io/agentsbx/getting-started/quick-start/#create-the-profile) exist for the same name, such as `demo.env` and `demo.token-cmd` under `~/.agentsbx/profiles/`. Reopen **New workspace** (+).

## No skills for a named target

Run `agentcfg status --json`. Agentctl matches the target name exactly. A custom target called `demo` with agent type `claude` does not match `claude`. Check for skill entries under `claude` or `codex`. All destinations must share one directory inside the host home.

## Zero skills copied

If skill entries exist but all are disabled, copying zero skills clears previously managed skills. Enable the intended ones in Agentcfg and [refresh the workspace](../../guides/together/#refresh-skills). If copying reports a link error, inspect the source link and keep its destination inside the skill.
