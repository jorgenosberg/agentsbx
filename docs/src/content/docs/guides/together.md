---
title: Using the tools together
---
## Share configuration

[Set up Agentcfg](https://jorgenosberg.github.io/agentcfg/getting-started/quick-start/) to manage local skills, hooks and instructions across agents. It can manage local files without Agentsbx.

## Run one clone

[Create a workspace](../../getting-started/quick-start/) with Agentsbx and Docker Sandboxes alone. Agentsbx passes `--skills off` at creation. Use a [profile kit](../access/#override-the-kit) for sandbox instructions. Local Agentcfg files do not automatically follow the clone.

## Manage sessions

Use [Agentctl](https://jorgenosberg.github.io/agentctl/getting-started/quick-start/) for a desktop or CLI view of sessions. Its current setup requires Apple Silicon macOS, `sbx`, Agentsbx and Agentcfg on your login shell path, and an Agentsbx profile. Check [its requirements](https://jorgenosberg.github.io/agentctl/getting-started/installation/) before installing. You can always reconnect directly with [Agentsbx](../workspaces/).
