# LogSense Web

React + TypeScript frontend for [LogSense](../README.md).

## Stack

- Vite · React 19 · TypeScript
- React Router · TanStack Query · Axios
- Tailwind CSS v4 · shadcn/ui-style components (Radix primitives)
- Dark mode via `next-themes`

## Development

```bash
cp .env.example .env
npm install
npm run dev
```

Runs at http://localhost:5173 with API proxy to http://localhost:8080.

Start the Go API first:

```bash
cd .. && docker compose up -d && go run ./cmd/server
```

## Demo login

Any email/password works (client-side demo auth until JWT is added on the backend).

## Project structure

```
src/
  components/   # UI + app chrome (sidebar, stat cards)
  hooks/        # Auth, TanStack Query hooks
  layouts/      # App shell + auth shell
  pages/        # Route-level views
  providers/    # Query + theme + auth
  routes/       # React Router config
  services/api/ # Axios client + API modules
  lib/          # Utilities (cn, formatters)
```
