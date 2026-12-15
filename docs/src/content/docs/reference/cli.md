---
title: CLI reference
---

Put launch flags before the profile. Supported agents are `claude`, `codex`, `copilot`, `opencode`.

Review [host changes](../../getting-started/installation/) before hardening. Save and push work before [removal](../../guides/workspaces/#remove-a-sandbox). The token wizard's `--new` option creates a private GitHub repository with your host login.

## agentsbx

Create and attach to single-repo Docker Sandboxes for coding agents

```text
agentsbx [flags] PROFILE AGENT OWNER/REPO [-- AGENT_ARGS...]
  -b, --branch string      branch to create or check out after cloning
  -c, --create             create the sandbox but don't attach
  -h, --help               help for agentsbx
  -p, --print              print the sandbox name and exit
  -v, --version            version for agentsbx
  -w, --workspace string   workspace name, for more than one sandbox per repo (defaults to the branch name)
```

## agentsbx completion

Generate the autocompletion script for the specified shell

```text
agentsbx completion bash|fish|powershell|zsh
  -h, --help   help for completion
```

## agentsbx harden

Apply one-time host settings (deny-all policy, no SSH agent forwarding, no shared skills)

```text
agentsbx harden [flags]
  -h, --help   help for harden
```

## agentsbx init

Set up a profile, harden the host and create a token, step by step

```text
agentsbx init [PROFILE] [flags]
  -h, --help   help for init
```

## agentsbx ls

List sandboxes with the profile, repo, and branch they were created with

```text
agentsbx ls [flags]
  -h, --help   help for ls
      --json   print JSON
```

## agentsbx profiles

List profiles

```text
agentsbx profiles [flags]
  -h, --help   help for profiles
```

## agentsbx rm

Remove sandboxes and their records

```text
agentsbx rm NAME... [flags]
  -f, --force   skip the confirmation prompt
  -h, --help    help for rm
```

## agentsbx token

Create a fine-grained GitHub token for one repo and store it in 1Password

```text
agentsbx token PROFILE OWNER/REPO [flags]
  -h, --help   help for token
      --new    create the repo on GitHub first
```
