#!/usr/bin/env bash
# One-time host setup. Stops running sandboxes and clears every local policy rule.
set -euo pipefail

# Global policy: nothing allowed. Kits add per-sandbox rules on top.
sbx policy reset --force
sbx policy init deny-all

# Sandboxes could otherwise sign and push with host SSH keys.
sbx settings set ssh.agentForwardingEnabled false
sbx settings set skills.defaultMode off
sbx settings set clipboard.imagePaste false
sbx settings set claude.remoteControl false

# Only Docker's own kits from remote sources; local kits stay allowed for this repo.
sbx settings set kit.allowedSources '["docker.io/docker/"]'

sbx daemon restart
sbx policy ls
