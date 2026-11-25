# Seeded Test Accounts & Editorial Catalog

All accounts below are automatically seeded by `seedDemoCatalog` in [`backend/internal/database/seed.go`](backend/internal/database/seed.go) on backend startup and can be used to test every role, permission, onboarding state, and publishing/reading flow.

> You can sign in on `/login` using **either the username or the email** alongside the password below.

## 1. Seeded User Credentials

| Username | Email | Password | Roles | Onboarding Completed | Best For Testing |
|---|---|---|---|---|---|
| `creed47` | `creed47@tibeb.app` | `TibebAdmin2026!` | `reader`, `writer`, `curator`, **`admin`** *(via `ADMIN_USERNAMES` in `.env`)* | Yes (`Tech`, `Design`, `Essays`, `Culture`) | Full `.env` **Admin** dashboard (`/studio` → Admin tab), creating/publishing posts, curating editions, custom PDF templates |
| `hanna` | `hanna@tibeb.app` | `tibeb-demo-pass-2026` | `reader`, `writer`, `curator` | Yes (`Essays`, `Culture`, `Food`, `Poetry`) | Established writer & circle owner (`Hanna's Table`), custom PDF template (`Addis Two-Column`), curated collection (`Sunday Slow Reading · Vol. 1`) |
| `samuel` | `samuel@tibeb.app` | `tibeb-demo-pass-2026` | `reader`, `writer`, `curator` | Yes (`Tech`, `Design`, `Essays`) | Tech/design writer & circle owner (`Slow Readers`), essays with code blocks, `Indigo Pocket Zine` PDF template |
| `lina` | `lina@tibeb.app` | `LinaWriter2026!` | `reader`, `writer` | Yes (`Fiction`, `Poetry`, `Culture`) | **Writer-without-Curator** RBAC: Studio Overview shows published fiction/poetry plus 1 **Draft** and 1 **Scheduled** post; Settings lets you toggle `curator` on |
| `dawit` | `dawit@tibeb.app` | `DawitCurator2026!` | `reader`, `curator` | Yes (`History`, `Culture`, `Essays`) | **Curator-without-Writer** RBAC: manages `The Archival Room` circle & `Roots & Horizons · Weekend Digest`, Studio prompts to enable `writer` if desired |
| `mira` | `mira@tibeb.app` | `MiraReader2026!` | `reader` | Yes (`Food`, `Essays`, `Fiction`) | Pure **Reader** flow: personalized `For you` feed, `Following` (`hanna`, `lina`), saved Library bookmarks, highlights, comments, and PDF downloads |
| `newbie` | `newbie@tibeb.app` | `NewbieFlow2026!` | `reader` | **No** (`false`) | **First-login Onboarding flow**: signing in automatically redirects to `/onboarding` to test multi-role selection + picking 3+ topics |

## 2. Seeded Blogs / Articles

| Title | Author | Category | Status |
|---|---|---|---|
| What the coffee ceremony taught me about slow writing | `hanna` | `ESSAY` | `published` |
| Designing digital essays that feel like print | `samuel` | `DESIGN & TECH` | `published` |
| The geometry of a woven border | `hanna` | `CULTURE` | `published` |
| The quiet mechanics of an afternoon rain in Addis | `lina` | `FICTION` | `published` |
| Offline-first PWAs for readers on the move | `samuel` | `TECH` | `published` |
| Berbere, patience, and the spice drawer as memory | `hanna` | `FOOD` | `published` |
| Three poems on morning light | `lina` | `POETRY` | `published` |
| Building Tibeb: Go, PostgreSQL, and pure-Go PDF presses | `creed47` | `TECH` | `published` |
| The station at midnight (Draft) | `lina` | `FICTION` | `draft` |
| Sunday letters from the train (Scheduled) | `lina` | `ESSAY` | `scheduled` |

## 3. Seeded Circles, Collections & PDF Templates

- **Circles:** `Hanna's Table` (`#welcome`, `#discussion`, `#writing-prompts`), `Slow Readers` (`#discussion`, `#print-templates`), `The Archival Room` (`#welcome`, `#weekend-editions`).
- **Curated Collections:** `Sunday Slow Reading · Vol. 1` (curated by `hanna`), `Roots & Horizons · Weekend Digest` (curated by `dawit`).
- **PDF Templates:** System presets (`Manuscript`, `Zine`, `Plain letter`) + custom public templates (`Addis Two-Column`, `Indigo Pocket Zine`).
