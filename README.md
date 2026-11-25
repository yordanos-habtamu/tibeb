# Tibeb · ጥበብ

**Write it well. Gather around it.**

A full-stack, mobile-first Progressive Web App (PWA) for long-form writing, preference-curated feeds, async community circles with nested discussions, curated reading editions, and custom user-designed PDF digital newsletters.

## Architecture

- **Frontend (Vercel):** Next.js 15 App Router, TypeScript, Tailwind CSS v4, TipTap rich editor, offline reading cache & installable PWA (`manifest.ts` + `public/sw.js`).
- **Backend (Render):** Go, Gin, GORM, Render Managed PostgreSQL, pure-Go PDF typesetting (`github.com/go-pdf/fpdf` + embedded UTF-8 TTF fonts + `go-qrcode`), custom `argon2id` + rotating `HttpOnly` JWT/refresh-token sessions, Google OAuth 2.0, Cloudflare R2 media uploads (with local disk fallback in dev), and background scheduled-post publisher.
- **Multi-Role RBAC:** Any user can hold `reader`, `writer`, and `curator` simultaneously (selected in onboarding and toggleable in Settings). Platform `admin` privileges are assigned cleanly via `ADMIN_USERNAMES` in `.env`.

## Local Development

### 1. Backend (Go + PostgreSQL)
```bash
cd backend
cp .env.example .env
# Update DATABASE_URL & ADMIN_USERNAMES in .env
go run ./cmd/api
```
The API starts on `http://localhost:8080`, runs GORM migrations, and seeds topics, built-in and custom PDF templates, 7 test user accounts across every role/onboarding state, 10 blogs (published, draft, scheduled), circles, and curated collections. See [`SEEDED_USERS.md`](SEEDED_USERS.md) for all seeded usernames, emails, and passwords.

### 2. Frontend (Next.js PWA)
```bash
cd frontend
cp .env.example .env.local
npm install
npm run dev
```
Open `http://localhost:3000`. Next.js proxies `/api/v1/*` and `/uploads/*` to `BACKEND_ORIGIN` so `HttpOnly` auth cookies stay strictly first-party across both local dev and Vercel ↔ Render production.

## Deploying to Production

### Backend + PostgreSQL on Render
1. Push this repository to GitHub.
2. In Render, create a new **Blueprint** pointing to `render.yaml`.
3. Render provisions both the `tibeb-db` Managed PostgreSQL database and the Dockerized `tibeb-api` Go web service.
4. Set environment variables on `tibeb-api`:
   - `FRONTEND_URL`: your Vercel production URL (e.g. `https://tibeb.vercel.app`)
   - `BACKEND_URL`: your Render service URL (e.g. `https://tibeb-api.onrender.com`)
   - `ADMIN_USERNAMES`: comma-separated usernames to grant admin privileges (e.g. `creed47`)
   - Optional: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, and `R2_*` credentials for Cloudflare R2 image storage.

### Frontend on Vercel
1. Import the repository in Vercel and set **Root Directory** to `frontend`.
2. Add environment variables:
   - `BACKEND_ORIGIN`: `https://tibeb-api.onrender.com`
   - `NEXT_PUBLIC_BACKEND_PUBLIC_URL`: `https://tibeb-api.onrender.com`
3. Deploy!
