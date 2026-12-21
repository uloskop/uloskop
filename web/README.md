# Web front end

Nuxt 4 static front end for the beehive scale service.

## Development

```bash
bun install
bun run dev
```

API requests to `/api` are proxied to `http://localhost:8000`. Optional env vars: `NUXT_PUBLIC_SITE_NAME`, `NUXT_PUBLIC_REPO_URL`.

## Static build

```bash
bun run typecheck
bun run generate
```

Output is written to `.output/public` (including `200.html` SPA fallback).
