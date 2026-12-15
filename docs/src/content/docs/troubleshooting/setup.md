---
title: Fix setup errors
---
## Unknown or missing profile

Check the active home and list profiles. These commands leave token contents private.

```sh
printf '%s\n' "${AGENTSBX_HOME:-$HOME}/.agentsbx/profiles"
agentsbx profiles
```

Start the name with a lowercase letter or digit. After that, lowercase letters, digits, dashes and underscores work. Check that `demo.env` and `demo.token-cmd` are readable in the same directory. A listed profile can still lack a token command.

## Missing MCP server

Inspect `sbx mcp ls --json`. For the default profile selection, register the empty server once if missing.

```sh
sbx mcp add none --command "$(command -v agentsbx)" --args mcp-none
```

## Clone or API request failed

Check the owner, token expiry, repository selection and vault access on the host. The wizard refuses an existing item. Verify which profiles use it before rotating credentials. Review `sbx policy log` for denied paths. A blocked `gh auth status` can reflect a denied user endpoint even when Git works. Try `git ls-remote origin` inside the sandbox.

## Wrong branch or repository

Check `agentsbx ls`. The branch is the creation request. Use `git status -sb` inside the clone for current state. Records live under `~/.agentsbx/sandboxes/` as one JSON file per name. Without a record the name alone cannot distinguish repository from workspace. Verify `git remote -v` before pushing. Choose a [fresh workspace](../../guides/workspaces/) if in doubt.
