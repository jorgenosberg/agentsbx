---
title: Quick start
---
Finish [host preparation](../installation/) first. The example uses `demo`, `octocat/hello-world` and `docs/example`. **Replace the repository with a test repository you own before granting access or creating a sandbox.** Keep the same shell for these steps.

## Create the profile

Use an unused profile name. Replacing an existing profile can overwrite its identity and token command. Decline hardening here. It can clear host rules and stop running sandboxes.

```sh
printf 'Your test repository (owner/name): '
read -r repo
agentsbx init demo
```

1. Enter your Git name and email. Enter a 1Password vault or leave it blank and supply your trusted host command.
2. Skip hardening. Accept registration of `none`, the MCP server with no tools, if offered.
3. Leave the first repository prompt empty. You'll configure access separately below.

Once `~/.agentsbx/profiles/demo.env` exists, check that the list includes `demo`. This only checks filenames. Creation also needs `demo.token-cmd` and a registered MCP server.

```sh
agentsbx profiles
```

## Grant access

With 1Password, run the wizard below. Choose **Only select repositories** and select just your test repository. Review [token permissions](../../guides/access/) before generating the token. Paste it only at the wizard prompt.

```sh
agentsbx token demo "$repo"
```

With a custom command, skip the wizard. Store and verify your token yourself.

## Start and reconnect

Preview the name, create without attaching, then check the list.

```sh
agentsbx -p -b docs/example demo claude "$repo"
agentsbx -c -b docs/example demo claude "$repo"
agentsbx ls
```

For the fictional repository, look for `demo-claude-hello-world-docs-example`. The clone comes from GitHub. Local edits on the host stay there.

Run this to attach. After leaving the agent, repeat it to reconnect to the same clone.

```sh
agentsbx -b docs/example demo claude "$repo"
```

Ask the agent to run `git status -sb`. Check the branch before editing. See [workspaces and cleanup](../../guides/workspaces/) when you're done.
