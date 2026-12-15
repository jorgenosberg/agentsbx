---
title: Profiles and access
---
## Limit the token

Use a fine-grained [GitHub personal access token](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens) for one repository you own. Choose a short expiry. The wizard requests Contents and Pull requests write access plus Metadata read. Drop pull request write if unnecessary. Use read-only contents for review.

The wizard checks the requested repository and asks GitHub for the first page of `/user/repos`. It requires exactly one matching result. This checks the list at setup time. It cannot prove the token type, permission levels or future scope. Public repositories may still be readable.

## Choose a host command

The profile directory is `~/.agentsbx/profiles/`. Setting `AGENTSBX_HOME` moves it to `$AGENTSBX_HOME/.agentsbx/profiles/`. Keep Git author and committer names and emails in `demo.env`. Start with the [example files](https://github.com/jorgenosberg/agentsbx/tree/main/examples/profiles).

:::caution
Treat `demo.token-cmd` like executable host code. Review it and the programs it calls. Keep the directory private. Never put a token in this file, the environment file or shell history.
:::

The wizard writes a command like this for 1Password. Replace the vault placeholder.

```text
op read "op://<vault>/gh-pat-{repo}/password"
```

For `octocat/hello-world`, `{owner}` expands to `octocat` and `{repo}` to `hello-world`. The default item is `gh-pat-hello-world`. For matching names across owners, use separate vaults via separate profiles or use `gh-pat-{owner}-{repo}` in the item path. Store each token under its corresponding name. Also [separate the workspaces](../workspaces/).

## Custom command

Enter one command that prints only the token to standard output. For example, replace this path with your own secret reader.

```text
/path/to/token-reader "{owner}" "{repo}"
```

Agentsbx passes the expanded command to `sbx` for a sandbox-scoped GitHub secret. It runs on the host. Custom readers bypass the wizard's repository checks. Verify permissions and rotate secrets in your own store. Inside the sandbox, the proxy handles authentication. Leave the `GH_TOKEN` placeholder alone.

## Check network and MCP access

On a deny-all host, the repository kit allows Git HTTPS and repository REST paths for Claude. Workload grants add up. Codex allows broader GitHub access. Inspect effective rules for each workload, including OpenCode and Copilot. GraphQL shares one endpoint across repositories. Rely on token permissions and use branch protection to restrict pushes to main.

```sh
sbx policy log
sbx mcp ls --json
```

MCP connections go through a host gateway outside the sandbox network policy. Agentsbx fixes the selection to one registered server to avoid dynamic discovery. Leave `demo.mcp` absent or empty for `none`. To grant tools, write a single reviewed server name there and create a fresh workspace.

## Override the kit

The binary embeds [default and repo kits](https://github.com/jorgenosberg/agentsbx/tree/main/kits). Creation replaces `~/.agentsbx/assets/` with extracted files. Keep edits elsewhere. Profiles and external workload images are separate.

Copy the default kit directory to `~/.agentsbx/kits/demo/` to replace the default v3 mixin. Preserve its context file and DELETE restrictions. Add only destinations you need to `runtime.allow` after reviewing policy logs. The repository kit still applies. Use a new workspace to test changes.
