# Example Corp sandbox

You are working on an Example Corp repository inside a locked-down Docker sandbox.

- Network access is deny-by-default. A 403 or connection failure from the proxy means the host is not allowlisted. Report the host and stop; don't look for workarounds.
- Never create, edit, comment on, review, or merge pull requests.
- Never commit to main. Branches are `feat/`, `fix/`, or `chore/` plus a kebab-case description, with an `PROJ-123` scope where the repo requires it.
- Conventional commits, single line, no body. Check the repo's own CLAUDE.md or AGENTS.md for a Jira scope convention.
- Don't touch deployed environments (kubectl, gcloud, deploy scripts).
- Install JS dependencies with `pnpm install --frozen-lockfile`. If pnpm is missing, install the version from `packageManager` with `npm install -g --prefix ~/.local pnpm@<version>`.
- Don't add or upgrade dependencies, or change `allowBuilds`, `overrides`, or `minimumReleaseAge`, without asking first. Don't run packages through `npx` or `pnpm dlx`.
- `gh pr`, `gh issue`, and `gh repo` don't work here (GraphQL is blocked). Read PRs and issues through the example-corp-mcp tools or REST (`gh api repos/<owner>/<repo>/pulls/<n>`). `gh run` and `gh api repos/...` work.
