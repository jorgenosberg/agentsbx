# Agentsbx documentation

Build from the repository root with the Node version in `docs/.nvmrc`.

```sh
npm ci --prefix docs
npm run build --prefix docs
```

The static output is in `docs/dist`. Preview at `/agentsbx/` with
`npm run preview --prefix docs`. Check search on the built site.

After CLI changes, run `go run ./docs > docs/src/content/docs/reference/cli.md`
and commit the result. The generator reads Cobra metadata and workload names.
It never executes command handlers. The Pages workflow compares its output
on every PR to main. The build does not run documentation examples.

## Publishing

In repository Settings → Pages, select GitHub Actions as the source.
Limit the github-pages environment to main. Only a push to main uploads
and deploys the site to https://jorgenosberg.github.io/agentsbx/.

## Family handoff

The header, navigation, hero, footer and styles are [shared files listed in the Agentcfg docs README](https://github.com/jorgenosberg/agentcfg/blob/main/docs/README.md#shared-with-agentsbx-and-agentctl).
Change them there first, then copy them here. They must stay identical.

- Replace the text fallback in ProductNav.astro when the approved flat marks arrive.
- Recheck all three sites from home and a nested article, including mobile dark mode.
