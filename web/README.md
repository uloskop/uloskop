# Web front end

Nuxt 4 static front end for the beehive scale service.

## Development

```bash
pnpm install
pnpm dev
```

API requests to `/api` are proxied to `http://localhost:8000`. Optional env vars: `NUXT_PUBLIC_SITE_NAME`, `NUXT_PUBLIC_REPO_URL`.

## Static build

```bash
pnpm nuxt typecheck
pnpm generate
```

Output is written to `.output/public` (including `200.html` SPA fallback).
