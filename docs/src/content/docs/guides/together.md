---
title: Using the tools together
description: Choose a sandbox profile and copy enabled skills into a workspace.
---

## Choose the right tool

- [Agentsbx profiles](https://jorgenosberg.github.io/agentsbx/getting-started/quick-start/#create-the-profile) define identity and token commands. Agentsbx can create and list sandboxes without the desktop app.
- [Agentcfg](https://jorgenosberg.github.io/agentcfg/getting-started/quick-start/) manages local agent configurations without a sandbox. Its [targets](https://jorgenosberg.github.io/agentcfg/reference/cli/agentcfg_target_add/) decide which skills each agent receives.
- Agentctl manages tabs and reconnects to sessions. Its CLI works without the desktop app. A skill copy failure can leave a usable agent session.

## Refresh skills

Run `agentcfg status` on the host. Check the exact target name against the agent in `agentctl ls`. Only enabled skills are packed. Hooks and instruction files outside those directories stay on the host.

:::caution[Review both copies first]
The archive includes hidden files. Remove secrets from the source. Links are followed within a skill. A link inside it that escapes the skill directory causes an error. Save sandbox edits elsewhere first. Copying removes the previous managed names and incoming names before extraction, so a failed copy can leave missing files.
:::

Choose **Copy skills** in the workspace menu or run this on the host for a workspace you own. This starts a stopped VM.

```sh
agentctl ls
printf 'Workspace name: '
read -r workspace
agentctl skills "$workspace"
```

The destination mirrors the host path relative to home, for example `~/.claude/skills`. The `.agentctl-skills` manifest tracks the last copy. Disabled skills disappear on the next successful sync. Sandbox-only skills with unrelated names stay in place.
