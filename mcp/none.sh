#!/bin/bash
# MCP stdio server with no tools. Gives personal sandboxes a static MCP set,
# since an empty --static-mcp falls back to dynamic mode.
PATH=/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin

while IFS= read -r line; do
  jq -c --unbuffered '
    select(has("id")) |
    {jsonrpc: "2.0", id} + (
      if .method == "initialize" then
        {result: {
          protocolVersion: (.params.protocolVersion // "2025-06-18"),
          capabilities: {tools: {}},
          serverInfo: {name: "none", version: "1.0.0"}}}
      elif .method == "ping" then {result: {}}
      elif .method == "tools/list" then {result: {tools: []}}
      else {error: {code: -32601, message: "method not found"}}
      end)
  ' <<<"$line" 2>/dev/null
done
