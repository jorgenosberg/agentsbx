import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// This is a GitHub Pages *project* site (jorgenosberg.github.io/agentsbx),
// so `base` must match the repo name or every internal link/asset breaks
// once deployed. Use `import.meta.env.BASE_URL` in custom components;
// never hard-code a leading "/".
export default defineConfig({
  site: 'https://jorgenosberg.github.io',
  base: '/agentsbx/',
  integrations: [
    starlight({
      title: 'agentsbx',
      description:
        'Run a coding agent in a Docker Sandbox with its own repository clone.',
      social: [
        { icon: 'github', label: 'GitHub', href: 'https://github.com/jorgenosberg/agentsbx' },
      ],
      customCss: ['./src/styles/docs.css'],
      // Muted syntax themes + surfaces matching the landing page's install
      // blocks (family colors come from family.css).
      expressiveCode: {
        themes: ['min-dark', 'min-light'],
        styleOverrides: {
          borderRadius: '8px',
          borderColor: 'var(--family-border)',
          codeBackground: 'var(--family-panel)',
          frames: {
            frameBoxShadowCssValue: 'none',
            terminalBackground: 'var(--family-panel)',
            terminalTitlebarBackground: 'var(--family-panel)',
            terminalTitlebarBorderBottomColor: 'var(--family-border)',
            terminalTitlebarDotsForeground: 'var(--sl-color-gray-4)',
            editorBackground: 'var(--family-panel)',
            editorActiveTabBackground: 'var(--family-panel)',
            editorTabBarBackground: 'var(--family-panel)',
          },
        },
      },
      editLink: {
        baseUrl: 'https://github.com/jorgenosberg/agentsbx/edit/main/docs/',
      },
      components: {
        Header: './src/components/Header.astro',
        Hero: './src/components/Hero.astro',
      },
      head: [
        { tag: 'script', content: "document.documentElement.dataset.product = 'agentsbx'" },
        { tag: 'meta', attrs: { property: 'og:image', content: 'https://jorgenosberg.github.io/agentsbx/preview.png' } },
      ],
      sidebar: [
        { label: 'Getting started', items: ['getting-started/installation', 'getting-started/quick-start'] },
        { label: 'Guides', items: ['guides/access', 'guides/workspaces', 'guides/together'] },
        { label: 'Reference', items: ['reference/cli'] },
        { label: 'Troubleshooting', items: ['troubleshooting/setup'] },
      ],
    }),
  ],
});
