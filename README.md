# agentsbx

agentsbx runs Claude Code and Codex in [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/) (`sbx`), one GitHub repo per sandbox. Each sandbox clones its repo into its own filesystem, gets a GitHub token scoped to that repo, and has deny-by-default network access.

## Requirements

- `sbx` installed (tested with v0.45.1)
- Go 1.26 or newer to build
- A way to get a GitHub token per repo, ideally a fine-grained PAT that covers only that repo

## Install

```sh
go install github.com/jorgenosberg/agentsbx/cmd/agentsbx@latest
```

Or clone the repo and run `make install`.

## Setup

The quick way is the wizard:

```sh
agentsbx init            # profile, optional harden, MCP server, first repo token
agentsbx token personal owner/repo    # a token for another repo later
```

`init` asks for the git identity and a 1Password vault, writes the profile files, and runs each of the manual steps below if you say yes. For the first repo it takes either an existing `owner/name` or creates a new private one with a README (using your `gh` login). `agentsbx token --new` does the same for a later repo. The sandbox always clones the repo from GitHub, so no local checkout is involved. `token` opens GitHub's new token form with the owner, expiry, and permissions (contents and pull requests write, metadata read) filled in. GitHub has no API for creating tokens, so you pick "Only select repositories", choose the repo, and click Generate token. Paste the token and it is checked against the GitHub API, and the wizard requires the authenticated repository list to contain just the requested repo, then saved to 1Password as `gh-pat-<repo>`. Without 1Password, give `init` your own token command and store the token yourself.

The manual steps:

```sh
agentsbx harden
sbx mcp add none --command "$(command -v agentsbx)" --args mcp-none
sbx secret set openai --oauth    # only for Codex; sandboxes created after this get it
```

`agentsbx harden` applies host-wide sbx settings: a deny-all network policy, no SSH agent forwarding, no shared skills, and only Docker's own remote kits. If the global network policy isn't already exactly deny-all, **it resets every existing sbx policy rule**, and the daemon restart at the end **stops running sandboxes**, so check `sbx policy ls` first if you already use sbx. On recent sbx versions the daemon asks for a policy after a reset. Pick Locked Down (deny-all), and `harden` checks the result and refuses to continue on anything else.

For repos with the same name under different owners, use separate profiles or include both placeholders in your token command (for example, `op read "op://Vault/gh-pat-{owner}-{repo}/password"`). Use `-w` to give the second sandbox a distinct name. Existing commands using only `{repo}` keep their current item names.

### Profiles

A profile sets the git identity, how to get the GitHub token, and optionally its own kit and MCP server. Profiles live in `~/.agentsbx` (or `$AGENTSBX_HOME/.agentsbx`):

| File | Required | Contents |
| --- | --- | --- |
| `profiles/<name>.env` | yes | Env vars for the sandbox, such as `GIT_AUTHOR_NAME` and `GIT_AUTHOR_EMAIL` |
| `profiles/<name>.token-cmd` | yes | One host command that prints a GitHub token. Use `{owner}` and `{repo}` for the owner and short name. Never put a literal token in the command. |
| `profiles/<name>.mcp` | no | The one MCP server the sandbox may use, registered with `sbx mcp add`. Defaults to `none`. |
| `kits/<name>/` | no | An sbx v3 mixin kit with agent instructions and network rules. Defaults to the built-in [`kits/default`](kits/default). |

Profile names use lowercase letters, digits, dashes, and underscores. To start from the example:

```sh
mkdir -p ~/.agentsbx/profiles
cp examples/profiles/personal.* ~/.agentsbx/profiles/
$EDITOR ~/.agentsbx/profiles/personal.env ~/.agentsbx/profiles/personal.token-cmd
agentsbx profiles
```

## Use

```sh
agentsbx personal claude octocat/hello-world
agentsbx personal claude octocat/hello-world -- --continue
agentsbx -b feat/new-parser personal codex octocat/hello-world    # second sandbox on its own branch
```

Sandboxes are named `<profile>-<agent>-<repo>`, plus `-<workspace>` when `-w` or `-b` is given (the workspace defaults to the branch name). Each workspace is a separate sandbox with its own clone. `-b` checks out the branch after cloning and creates it from the default branch if origin doesn't have it. The first run creates the sandbox and later runs reattach. The agent pushes branches to `origin` itself.

| Command | What it does |
| --- | --- |
| `agentsbx -c ...` | Create the sandbox without attaching |
| `agentsbx -p ...` | Print the sandbox name |
| `agentsbx ls [--json]` | List sandboxes with their profile, repo, branch, and status |
| `agentsbx rm [-f] NAME...` | Remove sandboxes (sbx also deletes the scoped secret) and their records |
| `agentsbx profiles` | List profiles |

agentsbx keeps a record of each sandbox it creates in `~/.agentsbx/sandboxes/<name>.json`, since sbx doesn't store the repo and the name can't be split back into repo and workspace. The built-in kits are written to `~/.agentsbx/assets` on create.

Every sandbox gets 4 CPUs and 8 GB of memory.

## MCP

Every sandbox is created with a static MCP set of one server: the profile's `.mcp` server, or `none` (`agentsbx mcp-none`, a server with no tools).

The static set matters because MCP traffic bypasses the network policy: the gateway runs on the host and connects to servers from there. A sandbox with an empty static set falls back to dynamic mode, where the agent can find and attach any server registered with `sbx mcp add`. With a static set, direct calls, `mcp-exec`, and `code-mode` all refuse tools from servers outside it (tested with sbx v0.45.1).

## Where the single-repo limit is enforced

- **GitHub token.** Use a fine-grained PAT that only covers the one repo. This is the limit that holds regardless of agent.
- **Network rules** in `kits/repo` limit github.com to that repo's git paths and api.github.com to calls on it. This holds for the Claude workload. The Codex workload allows github.com and api.github.com without limits, and kit allow rules add up, so with Codex only the token limits scope.
- **GraphQL** (`POST /graphql`, used by `gh pr`, `gh issue`, `gh repo`) can't be path-scoped, so only the token limits it. If agents shouldn't touch pull requests, give the PAT no pull request write permission.
- **Pushing to main** can't be blocked by the proxy (branch names are in the request body). Use branch protection.

`gh` ships in both workload images. It reads the proxy placeholder from `GH_TOKEN` and targets the repo through `GH_REPO`.

## Expanding access

1. Run a task and watch `sbx policy log` for blocked hosts.
2. Try a host for one sandbox: `sbx policy allow network --sandbox <name> <host>`.
3. Once it's clearly needed, add it to the profile kit's `runtime.allow` and recreate the sandbox (`agentsbx rm <name>`, then `agentsbx ...`).

Inspect what a sandbox actually gets with `sbx policy ls <name> --wide`.

## License

[MIT](LICENSE)
