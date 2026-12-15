---
title: Installation
---
Prepare the host once. You can run Agentsbx without Agentcfg or a local checkout.

## Install the tools

Install [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/) with the `sbx` CLI. The project has tested `sbx` v0.45.1. Install Go 1.26 or newer and put your Go binary directory on `PATH`.

```sh
go install github.com/jorgenosberg/agentsbx/cmd/agentsbx@latest
agentsbx --version
command -v sbx
```

Have a GitHub test repository you own with at least one commit. For managed tokens, sign in to the 1Password CLI (`op`) and choose a writable vault. Otherwise prepare a [custom token command](../../guides/access/#custom-command). You only need an authenticated host `gh` to create a new repository through the wizard.

## Inspect the host

```sh
sbx ls
sbx policy ls
sbx mcp ls --json
```

Review running sandboxes and save any rules you need to restore. Check where existing MCP servers connect before letting agents use them.

:::danger[Host-wide changes]
Hardening resets **every local policy rule** unless the only global network rule is already the default deny-all. Even then, the daemon restart stops running sandboxes. Save work across the host first.

It disables SSH agent forwarding, shared skills by default, image paste and Claude remote control. It restricts remote kits to Docker's own source. Local kits remain available.
:::

If you accept those changes, run the following once. Choose **Locked Down** if prompted. Otherwise skip this step and review your existing permissions before creating a sandbox.

```sh
agentsbx harden
sbx policy ls
```

## Choose an agent

Use `claude` for Claude Code, `codex` for Codex, `opencode` for OpenCode or `copilot` for GitHub Copilot. Allow 4 CPUs and 8 GB per sandbox. Arrange access to your chosen agent separately from GitHub repository access.

For Codex, configure OAuth on the host before creating the sandbox. This affects future sandboxes.

```sh
sbx secret set openai --oauth
```

Continue to [Quick start](../quick-start/).
