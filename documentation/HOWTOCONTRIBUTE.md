# Contribution Guide – AREA

This guide explains how to contribute effectively to the project: Git workflow, quality expectations, secrets handling, and CI integration.

---

## 1. Overview

- Default branch: `main` (protected)
- Contribution flow: PR to `dev` → peer review → merge to `main`
- Repository components:
  - API (Go)
  - Web Client (Vue 3 + Vite)
  - Mobile Client (Expo/React Native)
- CI (self‑hosted): build web, build/vet/test server on `dev` and `main`

---

## 2. Prerequisites

- Docker and Docker Compose (recommended)
- Node.js 20.19+ (or 22.12+) for the web client
- Go 1.24+ for the server
- Expo CLI (or `npx expo`) for the mobile app

---

## 3. Quick Setup (recommended)

1) Clone the repository and move to the project root

2) (Optional) Install the pre‑push hook to validate client folders:

```
bash .githooks/install.sh
```

3) Start the Docker environment:

```
docker compose up --build
```

Without Docker: see `README.md` for running API (Go), Web (Vite), and Mobile (Expo) locally.

---

## 4. Git Workflow (branches & commits)

- Working branches: `feat-<short-topic>`, `fix-<short-topic>` (optionally `feat-123-topic`)
- Conventional Commits are required:
  - Format: `type(scope): message`
  - Types: `feat`, `fix`, `chore`, `refactor`, `docs`, `test`
  - Examples: `feat(web): add connections page`, `fix(server): prevent 500 on /api/areas`

---

## 5. Minimum Quality Before PR → dev

- Server (Go):
  - `go build ./...`
  - `go vet ./...`
  - `go test ./...`
- Web (Vue/TS):
  - `npm ci && npm run build` (in `client_web`)
- Mobile (Expo):
  - App starts (`npx expo start` in `client_mobile`)

---

## 6. Git Hooks (optional)

- Install: `bash .githooks/install.sh`
- Uninstall: `bash .githooks/uninstall.sh`
- The pre‑push hook installs web/mobile dependencies if missing

---

## 7. Secrets and .env

- Do not commit secrets. Avoid committing `.env` files; share sensitive values through a private channel.
- See `README.md` and `docker-compose.yml` for important variables.

Mobile note (Ngrok): on real devices, `localhost` isn’t reachable for Google/GitHub OAuth.

Quick recipe:
```
docker compose up --build
ngrok http 8080
# set the Ngrok URL in .env (OAUTH_PUBLIC_BASE_URL, MOBILE_API_BASE_URL)
docker compose up -d --build
npm run mobile:clear
```
See details in `documentation/USER_GUIDE.md` (OAuth configuration section).

---

## 8. Opening a PR

- Target branch: `dev`
- Keep PRs small and focused (one topic per PR)
- Describe context, changes, and impact
- Server: add/update tests when relevant
- If API changes: update user/developer docs as needed

---

## 9. Continuous Integration (CI)

- Branches: `dev`, `main`
- Jobs: build web, build/vet/test server
- Requirement: all checks green before merge

---

## 10. Quick References

- Docker start: `docker compose up --build`
- API (Go): `server/` → `go run .`
- Web (Vite): `client_web/` → `npm run dev`
- Mobile (Expo): `client_mobile/` → `npx expo start`
- Git hook: `.githooks/install.sh`

---

## 11. Authors

- Hubert Touraine (Project Owner)
- Raphaël Chanliongco (Scrum Master)
- Jean-Baptiste Boshra (Developer)
- Gabin Rudigoz (Developer)
