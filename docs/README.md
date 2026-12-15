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

The baseline is [Agentcfg at 621575f](https://github.com/jorgenosberg/agentcfg/tree/621575f80ac7afdd9ab7c4a85102ae5b7f14f8a4/docs).
The dependency lock, collection, code theme and article styles come from that site.
Keep the supplied family.css local. The landing page uses the same Starlight
header as articles so both share search and theme state.

- Replace the text fallback in ProductNav.astro and the letter favicon when the approved flat marks arrive.
- When Agentctl publishes, switch its ProductNav.astro destination to https://jorgenosberg.github.io/agentctl/ and update the session guide links.
- Recheck all three sites from home and a nested article, including mobile dark mode.
