# User Guide – AREA

AREA is an IFTTT‑style automation platform. Connect services (Google, Discord, Outlook, GitHub, Weather, etc.) so that Actions trigger Reactions. This guide explains how to run the app, sign in, connect services, create applets (AREAs), and solve common issues.

---

## 1) What You Get

- Components:
  - API (Go) on port 8080
  - Web client (Vue + Nginx) on port 8081
  - Mobile client (Expo) that talks to the API
- Database: PostgreSQL (host port 5433 via Docker)
- Auth: Email/Password plus Google/GitHub login; OAuth connections for services (Google/Discord/Outlook, etc.)

---

## 2) Quick Start (Docker)

1) Clone the repo and go to the project root.

2) Optional: create a root `.env` if you need to customize URLs:

```
WEB_PUBLIC_BASE_URL=http://localhost:8081
OAUTH_PUBLIC_BASE_URL=http://localhost:8081
MOBILE_API_BASE_URL=http://localhost:8080
```

- `WEB_PUBLIC_BASE_URL`: public URL for the web app (served by Nginx on 8081)
- `OAUTH_PUBLIC_BASE_URL`: public base URL for OAuth callbacks (use a public URL when testing on a real phone)
- `MOBILE_API_BASE_URL`: API URL used by the mobile container

3) Start everything:

```
docker compose up --build
```

Access:
- API: http://localhost:8080
- Web: http://localhost:8081
- PostgreSQL: host 127.0.0.1, port 5433 (container port 5432)
- PgAdmin: http://localhost:5050 (admin@area.com / admin)

Tip: on first run, the DB is migrated and seeded (services, actions, reactions). The API exposes `/about.json` for a quick health check.

---

## 3) Sign In

- Open http://localhost:8081
- Create an account or sign in with Google/GitHub
- The web app stores your session and calls the API automatically

---

## 4) Connect Services

- Go to “Services” to browse available services
- Open “Connections” to link your accounts (Google, Discord, Outlook, etc.)
- Follow the OAuth flow, then return to the app

---

## 5) Create Your First AREA

- Open “Create AREA”
- Pick an Action (trigger) and a Reaction (what to do)
- Fill required parameters
- Save and enable the AREA

Manage your applets under “Applets”: list, favorite, enable/disable, delete, or trigger manually.

---

## 6) Mobile App (Expo)

Two ways to run it:
- With Docker: container `client_mobile` runs Expo in tunnel mode
- Locally:
  - `cd client_mobile && npm install`
  - `npx expo start`
  - Scan the QR code with Expo Go or use an emulator

API URL detection in the app:
- Tries your LAN IP on port 8080
- Android emulator fallback: `http://10.0.2.2:8080`
- Otherwise: `http://localhost:8080`

Force the API URL via `EXPO_PUBLIC_API_BASE_URL` (Docker sets it from `MOBILE_API_BASE_URL`).

APK: Nginx serves a placeholder at `/client.apk`. For a real APK, build one (e.g., with EAS or `expo prebuild`) and place it at `/usr/share/nginx/html/apk/client.apk` in the web container (volume `common` is shared between web and mobile containers).

---

## 7) OAuth Setup (Optional)

Some actions/reactions need OAuth. Configure credentials in your environment:
- Google: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_LOGIN_REDIRECT_URL`, `GOOGLE_OAUTH_REDIRECT_URL`, plus mobile variants
- Discord: `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET`, `DISCORD_REDIRECT_URL`
- Microsoft/Outlook: `MICROSOFT_CLIENT_ID`, `MICROSOFT_CLIENT_SECRET`, `MICROSOFT_REDIRECT_URL`, `MICROSOFT_TENANT`
- GitHub: `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `GITHUB_LOGIN_REDIRECT_URL`, `GITHUB_OAUTH_REDIRECT_URL`, plus mobile variants

Local callback examples (through Nginx on 8081):
- `http://localhost:8081/auth/google/callback`
- `http://localhost:8081/api/oauth/google/callback`

Testing on a real phone: use a public URL (e.g., via a tunnel) and set `OAUTH_PUBLIC_BASE_URL` accordingly.

See `server/internal/config/config.go` for the full list of supported variables.

---

## 8) Troubleshooting

- OAuth login fails
  - Check provider app settings and redirect URLs; use ports 8080 (API) and 8081 (Web)
  - Ensure Nginx proxies `/auth/*/callback` and `/api/oauth/*/callback` (built‑in)
- Mobile cannot reach API
  - Set `EXPO_PUBLIC_API_BASE_URL` or use `http://10.0.2.2:8080` on Android emulator
- APK not available
  - Replace the placeholder at `/usr/share/nginx/html/apk/client.apk` (shared `common` volume)
- Database connection issues
  - Use host port 5433 → container 5432; defaults: user `postgres`, password `password`, DB `area_db`
- 401 on `/api/*`
  - Ensure you are signed in; the clients send JWT automatically

---

## 9) Security Notes

- Always set a strong `JWT_SECRET` in production
- Use environment‑specific OAuth apps and redirect URLs
- Enable HTTPS in production (reverse proxy/ingress)
- Apply rate limiting if exposing the API publicly

---

## 10) Quick Links

- Start with Docker: `docker compose up --build`
- Web: http://localhost:8081
- API: http://localhost:8080
- API health: http://localhost:8080/about.json
- Web API client: `client_web/src/services/api.ts`
- Mobile API client: `client_mobile/src/services/api.ts`
