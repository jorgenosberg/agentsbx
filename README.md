# agentsbx

Docker Sandboxes setup for running Claude Code and Codex against work and personal projects. Each sandbox gets one GitHub repo, cloned into its own filesystem, and can't write anywhere else.

## Layout

- `kits/repo`: v3 mixin that clones `owner/repo` at create and limits git and API traffic to that repo.
- `kits/example-corp`, `kits/personal`: v3 mixins with agent instructions and network deny rules.
- `profiles/<profile>.env`: git identity and gh settings.
- `~/.agentsbx/profiles/<profile>.token-cmd`: host command that prints the GitHub token. `{repo}` is replaced with the repo name.
- `~/.agentsbx/sandboxes/<name>.json`: the profile, agent, repo, workspace, and branch each sandbox was created with. sbx doesn't keep the repo, and the name can't be split back into repo and workspace.
- `cmd/agentsbx`, `internal/`: the Go CLI. It sets a sandbox-scoped GitHub secret, creates the sandbox, and attaches.
- `agentsbx mcp-none`: MCP server with no tools, the static set for personal sandboxes.
- `agentsbx harden`: one-time host settings (deny-all policy, no SSH agent forwarding, no shared skills).

The kits and profile env files are embedded in the binary. On create, agentsbx writes them to `~/.agentsbx/assets` and points sbx there, so edits to them need a rebuild. `AGENTSBX_HOME` replaces `$HOME` for all of this.

## Setup

```sh
make install    # to $(go env GOPATH)/bin
agentsbx harden
sbx secret set openai --oauth    # ChatGPT sign-in for Codex; only sandboxes created after this get it
sbx mcp add example-corp-mcp --url https://mcp.example.com/mcp    # Google sign-in in the browser
sbx mcp add none --command "$(go env GOPATH)/bin/agentsbx" --args mcp-none
mkdir -p ~/.agentsbx/profiles
echo 'op read "op://<vault>/gh-pat-{repo}/password"' > ~/.agentsbx/profiles/example-corp.token-cmd
echo 'op read "op://<vault>/gh-pat-{repo}/password"' > ~/.agentsbx/profiles/personal.token-cmd
```

## Use

```sh
agentsbx example-corp claude example-corp/some-repo
agentsbx personal codex jorgenosberg/some-project
agentsbx example-corp claude example-corp/some-repo -- --continue
agentsbx -b feat/new-parser example-corp claude example-corp/some-repo    # second sandbox on its own branch
```

Sandboxes are named `<profile>-<agent>-<repo>`, plus `-<workspace>` when `-w` or `-b` is given (the workspace defaults to the branch name). Each workspace is a separate sandbox with its own clone. `-b` checks out the branch after cloning, creating it from the default branch if origin doesn't have it. The first run creates the sandbox, later runs reattach. The agent pushes branches to `origin` itself.

`agentsbx ls` lists sandboxes with their profile, repo, branch, and status (`--json` for scripts). Sandboxes created before records existed get profile and agent from the name, and the rest of the name as repo. `agentsbx rm NAME` removes a sandbox (sbx also deletes its scoped secret) and its record.

`-c` creates the sandbox without attaching, `-p` prints the sandbox name, and `agentsbx profiles` lists the profiles. agentctl uses these plus `ls --json` and `rm -f`.

## MCP

Every sandbox is created with a static MCP set: `example-corp-mcp` for Example Corp, `none` for personal. The Example Corp MCP server handles reads across all `example-corp/*` repos plus docs and GCP state. It runs every tool read-only, but its GCP tools use your own IAM, so the agent can read whatever logs and metrics you can.

The static set matters because MCP traffic bypasses the network policy: the gateway runs on the host and connects to servers from there. A sandbox with an empty static set falls back to dynamic mode, where the agent can find and attach any server registered with `sbx mcp add`. With a static set, direct calls, `mcp-exec`, and `code-mode` all refuse tools from servers outside it (tested with sbx v0.45.1).

## Where the single-repo limit is enforced

- **GitHub token.** Use a fine-grained PAT that only covers the one repo. This is the limit that holds regardless of agent.
- **Network rules** in `kits/repo` bound github.com to that repo's git paths and api.github.com to calls on it. This holds for the Claude workload. The Codex workload allows github.com and api.github.com unbounded, and kit allow rules add up, so with Codex only the token limits scope.
- **GraphQL** (`POST /graphql`, used by `gh pr`, `gh issue`, `gh repo`) can't be path-scoped, so only the token limits it. For Example Corp, give the PAT no pull request write permission; the REST PR deny in `kits/example-corp` doesn't cover GraphQL.
- **Pushing to main** can't be blocked by the proxy (branch names are in the request body). Use branch protection.

`gh` 2.100.0 ships in both workload images. It reads the proxy placeholder from `GH_TOKEN` and targets the repo through `GH_REPO`.

## Expanding access

1. Run a task and watch `sbx policy log` for blocked hosts.
2. Try a host for one sandbox: `sbx policy allow network --sandbox <name> <host>`.
3. Once it's clearly needed, add it to the profile kit's `runtime.allow` and recreate the sandbox (`sbx rm <name>`, then `agentsbx ...`).

Inspect what a sandbox actually gets with `sbx policy ls <name> --wide`.
