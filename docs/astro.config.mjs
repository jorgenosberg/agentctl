import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// This is a GitHub Pages *project* site (jorgenosberg.github.io/agentctl),
// so `base` must match the repo name or every internal link/asset breaks
// once deployed. Use `import.meta.env.BASE_URL` in custom components;
// never hard-code a leading "/".
const site = 'https://jorgenosberg.github.io';
const base = '/agentctl/';
const preview = new URL(base + 'preview.png', site).href;

export default defineConfig({
  site,
  base,
  integrations: [
    starlight({
      title: 'agentctl',
      description:
        'Manage sandbox workspaces and reconnect to running agent sessions.',
      head: [
        { tag: 'meta', attrs: { property: 'og:image', content: preview } },
        { tag: 'meta', attrs: { name: 'twitter:image', content: preview } },
      ],
      social: [
        { icon: 'github', label: 'GitHub', href: 'https://github.com/jorgenosberg/agentctl' },
      ],
      customCss: ['./src/styles/docs.css'],
      components: {
        Header: './src/components/Header.astro',
        Hero: './src/components/Hero.astro',
      },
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
        baseUrl: 'https://github.com/jorgenosberg/agentctl/edit/main/docs/',
      },
      sidebar: [
        { label: 'Getting started', items: ['getting-started/installation', 'getting-started/quick-start'] },
        { label: 'Guides', items: ['guides/together'] },
        { label: 'Reference', items: ['reference/sessions'] },
        { label: 'Troubleshooting', items: ['troubleshooting/setup'] },
      ],
    }),
  ],
});
