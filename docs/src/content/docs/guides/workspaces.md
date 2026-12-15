---
title: Workspaces and cleanup
---
## Pick a branch

Set `repo` to an existing test repository you own and [configure its token](../../getting-started/quick-start/) first. Put flags before the profile. The first command creates an independent clone. The second connects to it.

```sh
agentsbx -c -w review -b docs/example demo claude "$repo"
agentsbx -w review demo claude "$repo"
```

On creation, `-b` selects the remote branch if present or creates a local branch from the default branch. Without `-w` the branch becomes the workspace suffix. On an existing sandbox, `-b` is ignored. Switch with Git inside the clone or choose another workspace.

## Avoid name collisions

Names use `profile-agent-repo` plus an optional workspace. The owner is omitted. Repository and workspace names become lowercase with punctuation collapsed to dashes. Two owners with a `hello-world` repository can collide. Use different `-w` values and [distinct token items](../access/). Check the record before connecting.

```sh
name=$(agentsbx -p -w review demo claude "$repo")
agentsbx ls --json
sbx policy ls "$name" --wide
```

To continue a Claude conversation, forward agent arguments after the repository.

```sh
agentsbx -w review demo claude "$repo" -- --continue
```

## Remove a sandbox

:::danger[Save work first]
Removal destroys the clone, including uncommitted files and unpushed commits. Push your branch to your own repository and verify it on GitHub. Copy out other files you need. Check `name` against `agentsbx ls` before confirming.
:::

```sh
agentsbx rm "$name"
agentsbx ls
```

Removal clears the scoped secret and local sandbox record. Revoke unused tokens separately on GitHub and clean up the corresponding vault items.
