# Agentctl documentation

From the repository root, use Node.js 26 LTS and npm 11.20 or later. Both the frontend and docs disable dependency install scripts and use a three-day minimum release age for dependency resolution.

```sh
npm ci --prefix docs
npm run build --prefix docs
npm run preview --prefix docs
```

Open the printed preview origin at `/agentctl/`. The build only needs the docs tree. It runs no app builds, sandbox commands or examples.

## Publishing

In repository Settings, open Pages and select **GitHub Actions** as the source. Restrict the **github-pages** environment to **main**. Pull requests build on Linux with read-only repository access. Merging a change to the docs or Pages workflow into main publishes only `docs/dist` at https://jorgenosberg.github.io/agentctl/.

## Family handoff

The header, navigation, hero, footer and styles are [shared files listed in the Agentcfg docs README](https://github.com/jorgenosberg/agentcfg/blob/main/docs/README.md#shared-with-agentsbx-and-agentctl).
Change them there first, then copy them here. They must stay identical.

- Replace the text-only navigation and letter favicon when the approved flat marks arrive.
- Check the landing page and Installation at 320, 768 and 1440 px in both themes. Test the skip link, mobile menu, search and theme selection across page changes. Check all product links again after publishing.
