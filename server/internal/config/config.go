package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    JWT      JWTConfig
    OAuth    OAuthConfig
    Weather  WeatherConfig
    Hooks    HooksConfig
    Public   PublicConfig
    Client ClientConfig
}

type ServerConfig struct {
	Port string
	Host string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JWTConfig struct {
	Secret     string
	Expiration int
}

type OAuthConfig struct {
    Google  GoogleOAuthConfig
    Discord DiscordOAuthConfig
	Microsoft MicrosoftOAuthConfig
	GitHub  GitHubOAuthConfig
    Spotify SpotifyOAuthConfig
    Dropbox DropboxOAuthConfig
    X       XOAuthConfig
    Notion  NotionOAuthConfig
    Trello  TrelloOAuthConfig
    LinkedIn LinkedInOAuthConfig
    Twitch  TwitchOAuthConfig
    GitLab  GitLabOAuthConfig
    Todoist TodoistOAuthConfig
    Reddit  RedditOAuthConfig
    Dribbble DribbbleOAuthConfig
}

type GoogleOAuthConfig struct {
	ClientID     string
	ClientSecret string
    RedirectURLLogin string
    RedirectURLOAuth string
	RedirectURLLoginMobile string
    RedirectURLOAuthMobile string
}

type DiscordOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
}

type MicrosoftOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
    Tenant       string
}

type GitHubOAuthConfig struct {
    ClientID         string
    ClientSecret     string
    OAuthClientID    string // Separate OAuth App for service connections
    OAuthClientSecret string // Separate OAuth App for service connections
    MobileClientID   string
    MobileClientSecret string
    LoginMobileClientID string
    LoginMobileClientSecret string
    RedirectURLLogin string
    RedirectURLOAuth string
    RedirectURLLoginMobile string
    RedirectURLOAuthMobile string
}

type SpotifyOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
}

type DropboxOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
}

type XOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
    AuthURL      string
    TokenURL     string
    APIBase      string
    EventPath    string
    MessagePath  string
    Scopes       string
}

type NotionOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    AuthURL      string
    TokenURL     string
    APIBase      string
    Version      string
}

type TrelloOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
    AuthURL      string
    TokenURL     string
    APIBase      string
    Scopes       string
}

type GitLabOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    AuthURL      string
    TokenURL     string
    APIBase      string
    Scopes       string
}

type LinkedInOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
}

type TwitchOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
}

type RedditOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
}

type DribbbleOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
    MobileClientID     string
    MobileClientSecret string
}

type TodoistOAuthConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
    RedirectURLMobile string
    MobileClientID     string
    MobileClientSecret string
}

type WeatherConfig struct {
	APIKey string
}

type HooksConfig struct {
    PollingIntervalSeconds int
}

type PublicConfig struct {
    OAuthPublicBase string
}

type ClientConfig struct {
    WebBaseURL string
}

func Load() (*Config, error) {
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")
	_ = godotenv.Load()

	config := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			DBName:   getEnv("DB_NAME", "area_db"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "your-secret-key"),
			Expiration: getEnvAsInt("JWT_EXPIRATION", 24),
		},
		OAuth: OAuthConfig{
            Google: GoogleOAuthConfig{
                ClientID:         getEnv("GOOGLE_CLIENT_ID", ""),
                ClientSecret:     getEnv("GOOGLE_CLIENT_SECRET", ""),
                RedirectURLLogin: getEnv("GOOGLE_LOGIN_REDIRECT_URL", "http://localhost:8080/auth/google/callback"),
                RedirectURLOAuth: getEnv("GOOGLE_OAUTH_REDIRECT_URL", "http://localhost:8080/api/oauth/google/callback"),
				RedirectURLLoginMobile: getEnv("GOOGLE_LOGIN_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/auth/google/callback"),
                RedirectURLOAuthMobile: getEnv("GOOGLE_OAUTH_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/google/callback"),
            },

            Discord: DiscordOAuthConfig{
                ClientID:     getEnv("DISCORD_CLIENT_ID", ""),
                ClientSecret: getEnv("DISCORD_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("DISCORD_REDIRECT_URL", "http://localhost:8080/api/oauth/discord/callback"),
                RedirectURLMobile: getEnv("DISCORD_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/discord/callback"),
            },

            Microsoft: MicrosoftOAuthConfig{
                ClientID:     getEnv("MICROSOFT_CLIENT_ID", ""),
                ClientSecret: getEnv("MICROSOFT_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("MICROSOFT_REDIRECT_URL", "http://localhost:8080/api/oauth/outlook/callback"),
                RedirectURLMobile: getEnv("MICROSOFT_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/outlook/callback"),
                Tenant:       getEnv("MICROSOFT_TENANT", "common"),
        },

            GitHub: GitHubOAuthConfig{
                ClientID:         getEnv("GITHUB_CLIENT_ID", ""),
                ClientSecret:     getEnv("GITHUB_CLIENT_SECRET", ""),
                OAuthClientID:    getEnv("GITHUB_OAUTH_CLIENT_ID", getEnv("GITHUB_CLIENT_ID", "")),
                OAuthClientSecret: getEnv("GITHUB_OAUTH_CLIENT_SECRET", getEnv("GITHUB_CLIENT_SECRET", "")),
                MobileClientID:     getEnv("GITHUB_OAUTH_CLIENT_ID_MOBILE", ""),
                MobileClientSecret: getEnv("GITHUB_OAUTH_CLIENT_SECRET_MOBILE", ""),
                LoginMobileClientID: getEnv("GITHUB_CLIENT_ID_LOGIN", ""),
                LoginMobileClientSecret: getEnv("GITHUB_CLIENT_SECRET_LOGIN", ""),
                RedirectURLLogin: getEnv("GITHUB_LOGIN_REDIRECT_URL", "http://localhost:8080/auth/github/callback"),
                RedirectURLOAuth: getEnv("GITHUB_OAUTH_REDIRECT_URL", "http://localhost:8080/api/oauth/github/callback"),
                RedirectURLLoginMobile: getEnv("GITHUB_LOGIN_REDIRECT_URL_LOGIN", ""),
                RedirectURLOAuthMobile: getEnv("GITHUB_OAUTH_REDIRECT_URL_MOBILE", ""),
            },

            Spotify: SpotifyOAuthConfig{
                ClientID:     getEnv("SPOTIFY_CLIENT_ID", ""),
                ClientSecret: getEnv("SPOTIFY_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("SPOTIFY_REDIRECT_URL", ""),
                RedirectURLMobile: getEnv("SPOTIFY_REDIRECT_URL_MOBILE", ""),
            },

            Dropbox: DropboxOAuthConfig{
                ClientID:     getEnv("DROPBOX_CLIENT_ID", ""),
                ClientSecret: getEnv("DROPBOX_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("DROPBOX_REDIRECT_URL", "http://localhost:8080/api/oauth/dropbox/callback"),
                RedirectURLMobile: getEnv("DROPBOX_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/dropbox/callback"),
            },

            X: XOAuthConfig{
                ClientID:     getEnv("X_CLIENT_ID", ""),
                ClientSecret: getEnv("X_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("X_REDIRECT_URL", "http://localhost:8080/api/oauth/x/callback"),
                RedirectURLMobile: getEnv("X_REDIRECT_URL_MOBILE", getEnv("X_REDIRECT_URL", "http://localhost:8080/api/oauth/x/callback")),
                AuthURL:      getEnv("X_AUTH_URL", "https://twitter.com/i/oauth2/authorize"),
                TokenURL:     getEnv("X_TOKEN_URL", "https://api.twitter.com/2/oauth2/token"),
                APIBase:      getEnv("X_API_BASE", "https://api.twitter.com/2"),
                EventPath:    getEnv("X_EVENT_PATH", "/events"),
                MessagePath:  getEnv("X_MESSAGE_PATH", "/messages"),
                Scopes:       getEnv("X_SCOPES", "basic"),
            },

            Notion: NotionOAuthConfig{
                ClientID:     getEnv("NOTION_CLIENT_ID", ""),
                ClientSecret: getEnv("NOTION_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("NOTION_REDIRECT_URL", "http://localhost:8080/api/oauth/notion/callback"),
                AuthURL:      getEnv("NOTION_AUTH_URL", "https://api.notion.com/v1/oauth/authorize"),
                TokenURL:     getEnv("NOTION_TOKEN_URL", "https://api.notion.com/v1/oauth/token"),
                APIBase:      getEnv("NOTION_API_BASE", "https://api.notion.com/v1"),
                Version:      getEnv("NOTION_VERSION", "2022-06-28"),
            },

            Trello: TrelloOAuthConfig{
                ClientID:     getEnv("TRELLO_CLIENT_ID", ""),
                ClientSecret: getEnv("TRELLO_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("TRELLO_REDIRECT_URL", "http://localhost:8080/api/oauth/trello/callback"),
                RedirectURLMobile: getEnv("TRELLO_REDIRECT_URL_MOBILE", getEnv("TRELLO_REDIRECT_URL", "http://localhost:8080/api/oauth/trello/callback")),
                AuthURL:      getEnv("TRELLO_AUTH_URL", "https://trello.com/1/OAuthAuthorizeToken"),
                TokenURL:     getEnv("TRELLO_TOKEN_URL", "https://trello.com/1/OAuthGetAccessToken"),
                APIBase:      getEnv("TRELLO_API_BASE", "https://api.trello.com/1"),
                Scopes:       getEnv("TRELLO_SCOPES", "read,write,account"),
            },

            GitLab: GitLabOAuthConfig{
                ClientID:     getEnv("GITLAB_CLIENT_ID", ""),
                ClientSecret: getEnv("GITLAB_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("GITLAB_REDIRECT_URL", "http://localhost:8080/api/oauth/gitlab/callback"),
                AuthURL:      getEnv("GITLAB_AUTH_URL", "https://gitlab.com/oauth/authorize"),
                TokenURL:     getEnv("GITLAB_TOKEN_URL", "https://gitlab.com/oauth/token"),
                APIBase:      getEnv("GITLAB_API_BASE", "https://gitlab.com/api/v4"),
                Scopes:       getEnv("GITLAB_SCOPES", "read_user api"),
            },
            
            LinkedIn: LinkedInOAuthConfig{
                ClientID:     getEnv("LINKEDIN_CLIENT_ID", ""),
                ClientSecret: getEnv("LINKEDIN_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("LINKEDIN_REDIRECT_URL", "http://localhost:8080/api/oauth/linkedin/callback"),
                RedirectURLMobile: getEnv("LINKEDIN_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/linkedin/callback"),
            },

            Twitch: TwitchOAuthConfig{
                ClientID:     getEnv("TWITCH_CLIENT_ID", ""),
                ClientSecret: getEnv("TWITCH_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("TWITCH_REDIRECT_URL", "http://localhost:8080/api/oauth/twitch/callback"),
                RedirectURLMobile: getEnv("TWITCH_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/twitch/callback"),
            },
      
            Todoist: TodoistOAuthConfig{
                ClientID:     getEnv("TODOIST_CLIENT_ID", ""),
                ClientSecret: getEnv("TODOIST_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("TODOIST_REDIRECT_URL", "http://localhost:8080/api/oauth/todoist/callback"),
                RedirectURLMobile: getEnv("TODOIST_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/todoist/callback"),
                MobileClientID:     getEnv("TODOIST_CLIENT_ID_MOBILE", getEnv("TODOIST_CLIENT_ID", "")),
                MobileClientSecret: getEnv("TODOIST_CLIENT_SECRET_MOBILE", getEnv("TODOIST_CLIENT_SECRET", "")),
            },
      
            Reddit: RedditOAuthConfig{
                ClientID:     getEnv("REDDIT_CLIENT_ID", ""),
                ClientSecret: getEnv("REDDIT_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("REDDIT_REDIRECT_URL", "http://localhost:8080/api/oauth/reddit/callback"),
                RedirectURLMobile: getEnv("REDDIT_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/reddit/callback"),
            },

            Dribbble: DribbbleOAuthConfig{
                ClientID:     getEnv("DRIBBBLE_CLIENT_ID", ""),
                ClientSecret: getEnv("DRIBBBLE_CLIENT_SECRET", ""),
                RedirectURL:  getEnv("DRIBBBLE_REDIRECT_URL", "http://localhost:8080/api/oauth/dribbble/callback"),
                RedirectURLMobile: getEnv("DRIBBBLE_REDIRECT_URL_MOBILE", "https://frontierless-armanda-undebased.ngrok-free.dev/api/oauth/dribbble/callback"),
                MobileClientID:     getEnv("DRIBBBLE_CLIENT_ID_MOBILE", getEnv("DRIBBBLE_CLIENT_ID", "")),
                MobileClientSecret: getEnv("DRIBBBLE_CLIENT_SECRET_MOBILE", getEnv("DRIBBBLE_CLIENT_SECRET", "")),
            },
		},
		Weather: WeatherConfig{
			APIKey: getEnv("OPENWEATHER_API_KEY", ""),
		},
        Hooks: HooksConfig{
            PollingIntervalSeconds: getEnvAsInt("POLLING_INTERVAL_SECONDS", 30),
        },
        Public: PublicConfig{
            OAuthPublicBase: getEnv("EXPO_PUBLIC_OAUTH_PUBLIC_BASE", ""),
        },
        Client: ClientConfig{
            WebBaseURL: getEnv("WEB_PUBLIC_BASE_URL", "http://localhost:8081"),
        },
    }

	return config, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return fallback
}
