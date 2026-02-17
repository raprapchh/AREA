# AREA - Developer Guide

> Automation platform: Action → Reaction triggers across 20+ services

## Table of Contents

1. [Architecture](#architecture)
2. [Tech Stack](#tech-stack)
3. [Project Structure](#project-structure)
4. [Quick Start](#quick-start)
5. [API Documentation](#api-documentation)
6. [Service Integration](#service-integration)
7. [OAuth Configuration](#oauth-configuration)
8. [Deployment](#deployment)

---

## Architecture

### Core Concept

**AREA** = **Action** (trigger) + **Reaction** (execution)

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  Client Web │     │Client Mobile│     │  PostgreSQL │
│   (Vue.js)  │◄───►│(React Native)│◄───►│  Database   │
└─────────────┘     └─────────────┘     └─────────────┘
       │                   │                     ▲
       └───────┬───────────┘                     │
               │                                 │
               ▼                                 │
       ┌─────────────┐                          │
       │ API Server  │──────────────────────────┘
       │  (Go/Gin)   │
       └─────────────┘
               │
       ┌───────┼───────┐
       ▼       ▼       ▼
    [OAuth Services + Webhooks]
```

### Execution Flow

1. **Hook Service** polls every 30s
2. **Connector** checks action conditions
3. **Reaction** executes if triggered
4. **Hook** logs execution result

---

## Tech Stack

| Component | Tech | Version |
|-----------|------|---------|
| Backend | Go | 1.24.7 |
| Framework | Gin | 1.11.0 |
| ORM | GORM | 1.31.0 |
| Database | PostgreSQL | 15 |
| Auth | JWT + OAuth2 | - |
| Web | Vue.js 3 + TypeScript | - |
| Mobile | React Native + Expo | - |
| Build | Docker Compose | - |

---

## Project Structure

```
area/
├── server/
│   ├── cmd/main.go              # Entry point
│   ├── internal/
│   │   ├── config/              # Configuration
│   │   ├── models/              # GORM models
│   │   ├── handlers/            # HTTP handlers
│   │   ├── services/            # Business logic
│   │   │   ├── hook_service.go  # AREA polling/execution
│   │   │   └── oauth_service.go # Token management
│   │   ├── connectors/          # Service connectors (20+)
│   │   ├── database/            # DB connection + seeds
│   │   └── middleware/          # Auth, CORS
│   └── pkg/auth/                # JWT utilities
│
├── client_web/
│   └── src/
│       ├── components/          # Vue components
│       ├── pages/               # Route pages
│       ├── router/              # Vue Router
│       └── services/api.ts      # API client
│
├── client_mobile/
│   ├── app/                     # Expo screens
│   ├── src/
│   │   ├── screens/             # React Native screens
│   │   ├── services/api.ts      # API client
│   │   └── contexts/            # Auth, Theme contexts
│
└── docker-compose.yml           # Docker orchestration
```

---

## Quick Start

### Docker (Recommended)

```bash
git clone <repo-url>
cd area
cp .env.example .env
docker compose up --build
```

Access:
- API: `http://localhost:8080`
- Web: `http://localhost:3000`
- Swagger: `http://localhost:8080/swagger/index.html`

### Manual Setup

**Backend:**
```bash
cd server
go mod download
cp .env.example .env
go run cmd/main.go
```

**Web:**
```bash
cd client_web
npm install
npm run dev
```

**Mobile:**
```bash
cd client_mobile
npm install
npx expo start
```

---

## API Documentation

Full API documentation is available via **Swagger**:

- Local: `http://localhost:8080/swagger/index.html`
- File: `documentation/swagger.yaml`

### Authentication

All endpoints (except `/auth/*`) require:
```http
Authorization: Bearer <jwt_token>
```

### Key Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| POST | `/auth/register` | Register user |
| POST | `/auth/login` | Login (returns JWT) |
| GET | `/api/services` | List services |
| GET | `/api/areas` | List user AREAs |
| POST | `/api/areas` | Create AREA |
| PUT | `/api/areas/:id/toggle` | Enable/disable |
| POST | `/api/connections/:service` | OAuth connection |
| GET | `/api/oauth/:service/callback` | OAuth callback |

For detailed schemas, request/response examples, and all endpoints, see the Swagger documentation.

---

## Service Integration

### Available Services

**OAuth Services:** Google (Gmail, Calendar, Drive, Sheets, Tasks), GitHub, Discord, Spotify, Twitter/X, Reddit, Instagram, LinkedIn, Dribbble, Twitch

**API Key Services:** Weather, Timer

### Adding a New Service

#### 1. Create Connector

```go
// server/internal/connectors/myservice.go
package connectors

type MyServiceConnector struct {
    token string
    client *http.Client
}

func NewMyServiceConnector(token string) *MyServiceConnector {
    return &MyServiceConnector{
        token: token,
        client: &http.Client{Timeout: 10 * time.Second},
    }
}

func (c *MyServiceConnector) CheckAction(since time.Time) (bool, map[string]interface{}, error) {
    // Implement action check
    return true, map[string]interface{}{"data": "value"}, nil
}

func (c *MyServiceConnector) ExecuteReaction(params map[string]interface{}) error {
    // Implement reaction execution
    return nil
}

func ExecuteMyServiceAction(actionName string, params map[string]interface{},
    userID, token string) (bool, map[string]interface{}, error) {
    connector := NewMyServiceConnector(token)
    switch actionName {
    case "new_item":
        return connector.CheckAction(time.Now().Add(-30 * time.Second))
    default:
        return false, nil, fmt.Errorf("unknown action: %s", actionName)
    }
}

func ExecuteMyServiceReaction(reactionName string, params map[string]interface{},
    userID, token string, actionData map[string]interface{}) error {
    connector := NewMyServiceConnector(token)
    switch reactionName {
    case "create_item":
        return connector.ExecuteReaction(params)
    default:
        return fmt.Errorf("unknown reaction: %s", reactionName)
    }
}
```

#### 2. Add OAuth Handler

```go
// server/internal/handlers/oauth_connections.go

func ConnectMyService(c *gin.Context) {
    userID := c.GetString("user_id")
    cfg := config.GetConfig()
    
    oauth2Config := &oauth2.Config{
        ClientID:     cfg.MyServiceOAuthConfig.ClientID,
        ClientSecret: cfg.MyServiceOAuthConfig.ClientSecret,
        RedirectURL:  cfg.MyServiceOAuthConfig.RedirectURL,
        Scopes:       []string{"read", "write"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://myservice.com/oauth/authorize",
            TokenURL: "https://myservice.com/oauth/token",
        },
    }
    
    url := oauth2Config.AuthCodeURL(userID)
    c.JSON(http.StatusOK, gin.H{"auth_url": url})
}

func MyServiceCallback(c *gin.Context) {
    code := c.Query("code")
    userID := c.Query("state")
    
    token, err := oauth2Config.Exchange(context.Background(), code)
    if err != nil {
        c.Redirect(http.StatusFound, "/connections?status=error")
        return
    }
    
    oauthService := services.NewOAuthService()
    err = oauthService.StoreToken(userID, "myservice", token)
    c.Redirect(http.StatusFound, "/connections?status=success&service=myservice")
}
```

#### 3. Seed Database

```go
// server/internal/database/additional_services.go

func seedMyServiceActionsReactions(serviceID uuid.UUID) error {
    actions := []models.Action{
        {
            ServiceID:   serviceID,
            Name:        "new_item",
            Description: "New Item Created",
            Parameters: json.RawMessage(`{
                "category": {"type": "string", "required": false}
            }`),
        },
    }
    
    reactions := []models.Reaction{
        {
            ServiceID:   serviceID,
            Name:        "create_item",
            Description: "Create New Item",
            Parameters: json.RawMessage(`{
                "title": {"type": "string", "required": true}
            }`),
        },
    }
    
    database.DB.Create(&actions)
    database.DB.Create(&reactions)
    return nil
}
```

#### 4. Integrate Hook Service

```go
// server/internal/services/hook_service.go

func (s *HookService) checkPollingArea(area models.Area) {
    switch area.Action.Service.Name {
    case "myservice":
        go s.checkMyServiceAction(area)
    }
}

func (s *HookService) checkMyServiceAction(area models.Area) {
    token, _ := s.oauthService.GetToken(area.UserID, "myservice")
    params := s.getActionParams(area.ID)
    
    triggered, actionData, err := connectors.ExecuteMyServiceAction(
        area.Action.Name, params, area.UserID, token.AccessToken)
    
    if err != nil {
        s.createErrorHook(area, err)
        return
    }
    
    if triggered {
        s.executeReaction(area, actionData)
        s.createSuccessHook(area)
    }
}

func (s *HookService) executeReaction(area models.Area, actionData map[string]interface{}) {
    switch area.Reaction.Service.Name {
    case "myservice":
        token, _ := s.oauthService.GetToken(area.UserID, "myservice")
        params := s.getReactionParams(area.ID)
        connectors.ExecuteMyServiceReaction(
            area.Reaction.Name, params, area.UserID, token.AccessToken, actionData)
    }
}
```

#### 5. Add Frontend Integration

**Web (Vue):**
```typescript
// client_web/src/services/api.ts
export const connectMyService = async () => {
  return authFetch('/connections/myservice', { method: 'POST' });
};
```

**Mobile (React Native):**
```typescript
// client_mobile/src/services/api.ts
export const connectMyService = async () => {
  return apiClient.post('/connections/myservice');
};
```

#### 6. Environment Variables

```bash
# .env
MYSERVICE_CLIENT_ID=xxx
MYSERVICE_CLIENT_SECRET=xxx
MYSERVICE_REDIRECT_URL=http://localhost:8080/api/oauth/myservice/callback
```

---

## OAuth Configuration

### Standard Pattern

```bash
SERVICE_CLIENT_ID=xxx
SERVICE_CLIENT_SECRET=xxx
SERVICE_REDIRECT_URL=http://localhost:8080/api/oauth/service/callback
```

### Service-Specific Configs

**Google:**
```bash
GOOGLE_CLIENT_ID=xxx.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=xxx
GOOGLE_LOGIN_REDIRECT_URL=http://localhost:8080/auth/google/callback
GOOGLE_OAUTH_REDIRECT_URL=http://localhost:8080/api/oauth/google/callback
```
Scopes: `gmail`, `calendar`, `drive`, `docs`, `sheets`, `tasks`

**GitHub (2 OAuth Apps):**
```bash
GITHUB_CLIENT_ID=xxx                    # Login
GITHUB_CLIENT_SECRET=xxx
GITHUB_LOGIN_REDIRECT_URL=http://localhost:8080/auth/github/callback

GITHUB_OAUTH_CLIENT_ID=yyy              # Service connection
GITHUB_OAUTH_CLIENT_SECRET=yyy
GITHUB_OAUTH_REDIRECT_URL=http://localhost:8080/api/oauth/github/callback
```

**Discord:**
```bash
DISCORD_CLIENT_ID=xxx
DISCORD_CLIENT_SECRET=xxx
DISCORD_REDIRECT_URL=http://localhost:8080/api/oauth/discord/callback
DISCORD_BOT_TOKEN=xxx  # Required for actions/reactions
```
Bot permissions: `68608` (View Channels, Send Messages, Read History)

**Other Services:**
- Spotify, Twitter/X, Reddit, Instagram, LinkedIn, Dribbble, Twitch follow standard pattern

**API Key Services:**
```bash
OPENWEATHER_API_KEY=xxx  # Weather service
```

**JWT:**
```bash
JWT_SECRET=your_super_secret_key_minimum_32_chars
```

---

## Deployment

### Docker Production

```bash
docker compose -f docker-compose.prod.yml build
docker compose -f docker-compose.prod.yml up -d
docker compose logs -f
```

### Environment Variables

```bash
DATABASE_URL=postgresql://user:password@db:5432/area_production
JWT_SECRET=super_secret_production_key_minimum_32_chars
GIN_MODE=release
PORT=8080
VITE_API_URL=https://api.your-domain.com
```

### Database Backup

```bash
docker exec area_postgres pg_dump -U postgres area_db > backup.sql
docker exec -i area_postgres psql -U postgres area_db < backup.sql
```

### Health Check

```bash
curl http://localhost:8080/health
```

---

## Best Practices

**Backend:**
- Use `GetTokenWithRefresh()` for OAuth token refresh
- Log with service prefix: `[Gmail] Sending email...`
- Handle errors and create error hooks
- Use timeouts on HTTP requests (10s)
- Never log tokens/secrets

**Frontend:**
- Use `authFetch()` for authenticated calls
- Handle token expiration (redirect to login)
- Validate forms client-side
- Show loading states during operations

**Security:**
- HTTPS in production
- JWT secret minimum 32 characters
- Environment variables for all secrets
- CORS properly configured
- Input validation on all endpoints

---

## Troubleshooting

**OAuth Token Issues:**
- Check logs: `docker logs area_server | grep OAuth`
- Verify refresh token exists
- Reconnect service if refresh fails

**Discord Not Working:**
- Verify `DISCORD_BOT_TOKEN` is set
- Check bot invited to server with permissions `68608`
- Enable "MESSAGE CONTENT INTENT" in Discord Developer Portal

**AREA Not Triggering:**
- Verify AREA is enabled (`is_active: true`)
- Check OAuth connection exists
- Verify action/reaction parameters
- Check hook service logs: `docker logs area_server | grep Hook`

**Database Migration Issues:**
- Run migrations: `go run migrations/migrate.go`
- Check seed data: `docker logs area_server | grep Seed`

---

**Version:** 1.0.0  
**Last Updated:** 2025
