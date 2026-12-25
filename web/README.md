# Mascut's website

A static page made with [Astro](https://astro.build).

```bash
pnpm install
pnpm dev        # http://localhost:4321
pnpm types      # types
pnpm check      # lint and format
SITE_URL=https://your-domain pnpm build   # into dist/
```

- `SITE_URL` is the address used for search engines, the sitemap and sharing. Without it a placeholder is used, so set it before the site goes online.
- Text and links: `src/data/`. The version comes from `gui/frontend/package.json`.
- Fonts are cut to the letters the site needs by `uv run scripts/fonts.py`. The sharing picture and icon: `uv run scripts/og.py`.
- Cloudflare builds and publishes it (`wrangler.jsonc`) after every push to `main`. Settings there: path `/web`, build command `pnpm build`, deploy command `npx wrangler deploy`, build variable `SITE_URL`.
