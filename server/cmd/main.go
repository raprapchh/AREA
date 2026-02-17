package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"area-server/internal/config"
	"area-server/internal/database"
	"area-server/internal/handlers"
	"area-server/internal/middleware"
	"area-server/internal/services"
	"area-server/pkg/auth"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	if err := database.Seed(); err != nil {
		log.Fatalf("Failed to seed database: %v", err)
	}

	if err := database.SeedAdditionalServices(); err != nil {
		log.Fatalf("failed to seed additional services: %v", err)
	}

	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Expiration)

	hookService := services.NewHookService()
	hookService.Start()

	authHandler := handlers.NewAuthHandler(jwtManager, cfg)
	userHandler := handlers.NewUserHandler()
	serviceHandler := handlers.NewServiceHandler(jwtManager)
	actionHandler := handlers.NewActionHandler(jwtManager)
	reactionHandler := handlers.NewReactionHandler(jwtManager)
    areaHandler := handlers.NewAreaHandler(jwtManager, hookService)
	hookHandler := handlers.NewHookHandler(jwtManager)
	aboutHandler := handlers.NewAboutHandler()
	adminHandler := handlers.NewAdminHandler(jwtManager)
	webhookHandler := handlers.NewWebhookHandler(jwtManager, hookService)
	areaParamsHandler := handlers.NewAreaParamsHandler(jwtManager)
	oauthConnectionsHandler := handlers.NewOAuthConnectionsHandler(jwtManager, cfg)

	router := setupRouter(cfg, jwtManager, authHandler, userHandler, serviceHandler, actionHandler, reactionHandler, areaHandler, hookHandler, aboutHandler, adminHandler, webhookHandler, areaParamsHandler, oauthConnectionsHandler)

	server := &http.Server{
		Addr:    cfg.Server.Host + ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

    

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

    

	hookService.Stop()

    
}

func setupRouter(cfg *config.Config, jwtManager *auth.JWTManager, authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler, serviceHandler *handlers.ServiceHandler, actionHandler *handlers.ActionHandler, reactionHandler *handlers.ReactionHandler, areaHandler *handlers.AreaHandler, hookHandler *handlers.HookHandler, aboutHandler *handlers.AboutHandler, adminHandler *handlers.AdminHandler, webhookHandler *handlers.WebhookHandler, areaParamsHandler *handlers.AreaParamsHandler, oauthConnectionsHandler *handlers.OAuthConnectionsHandler) *gin.Engine {
	if cfg.Server.Host == "0.0.0.0" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())

	router.GET("/about.json", aboutHandler.GetAbout)
	

	webhooks := router.Group("/webhooks")
	{
		webhooks.POST("/:service", webhookHandler.ReceiveWebhook)
		webhooks.POST("/:service/test", webhookHandler.TestWebhook)
	}
	
	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
		
		// Google OAuth for login (Sign in with Google)
		auth.GET("/google", authHandler.GoogleLogin)
		auth.GET("/google/callback", authHandler.GoogleCallback)
		
		// GitHub OAuth for login (Sign in with GitHub)
		auth.GET("/github", authHandler.GitHubLogin)
		auth.GET("/github/callback", authHandler.GitHubCallback)
		
		// OAuth connections for services (requires authentication)
		auth.GET("/google/connect/callback", oauthConnectionsHandler.GoogleCallback)
		auth.GET("/discord/callback", oauthConnectionsHandler.DiscordCallback)
		auth.GET("/outlook/callback", oauthConnectionsHandler.OutlookCallback)
		auth.GET("/spotify/callback", oauthConnectionsHandler.SpotifyCallback)
		auth.GET("/dropbox/callback", oauthConnectionsHandler.DropboxCallback)
		auth.GET("/notion/callback", oauthConnectionsHandler.NotionCallback)
		auth.GET("/x/callback", oauthConnectionsHandler.XCallback)
		auth.GET("/gitlab/callback", oauthConnectionsHandler.GitLabCallback)
		auth.GET("/trello/callback", oauthConnectionsHandler.TrelloCallback)
		auth.GET("/twitch/callback", oauthConnectionsHandler.TwitchCallback)
		auth.GET("/reddit/callback", oauthConnectionsHandler.RedditCallback)
		auth.GET("/dribbble/callback", oauthConnectionsHandler.DribbbleCallback)
	}

	router.GET("/api/oauth/google/callback", oauthConnectionsHandler.GoogleCallback)
	router.GET("/api/oauth/discord/callback", oauthConnectionsHandler.DiscordCallback)
	router.GET("/api/oauth/outlook/callback", oauthConnectionsHandler.OutlookCallback)
	router.GET("/api/oauth/github/callback", oauthConnectionsHandler.GitHubCallback)
	router.GET("/api/oauth/spotify/callback", oauthConnectionsHandler.SpotifyCallback)
	router.GET("/api/oauth/dropbox/callback", oauthConnectionsHandler.DropboxCallback)
	router.GET("/api/oauth/trello/callback", oauthConnectionsHandler.TrelloCallback)
	router.GET("/api/oauth/notion/callback", oauthConnectionsHandler.NotionCallback)
	router.GET("/api/oauth/x/callback", oauthConnectionsHandler.XCallback)
	router.GET("/api/oauth/linkedin/callback", oauthConnectionsHandler.LinkedInCallback)
	router.GET("/api/oauth/twitch/callback", oauthConnectionsHandler.TwitchCallback)
	router.GET("/api/oauth/reddit/callback", oauthConnectionsHandler.RedditCallback)
	router.GET("/api/oauth/gitlab/callback", oauthConnectionsHandler.GitLabCallback)
	router.GET("/api/oauth/todoist/callback", oauthConnectionsHandler.TodoistCallback)
	router.GET("/api/oauth/dribbble/callback", oauthConnectionsHandler.DribbbleCallback)

	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware(jwtManager))
	{
		api.GET("/profile", authHandler.Profile)
		
		users := api.Group("/users")
		{
			users.GET("/profile", userHandler.GetProfile)
			users.PUT("/profile", userHandler.UpdateProfile)
			users.DELETE("/account", userHandler.DeleteAccount)
		}
		
		services := api.Group("/services")
		{
			services.GET("", serviceHandler.GetServices)
			services.GET("/:id", serviceHandler.GetService)
			services.GET("/:id/actions", serviceHandler.GetServiceActions)
			services.GET("/:id/reactions", serviceHandler.GetServiceReactions)
			
			services.GET("/user/subscriptions", serviceHandler.GetUserServices)
			services.POST("/:id/subscribe", serviceHandler.SubscribeToService)
			services.DELETE("/:id/unsubscribe", serviceHandler.UnsubscribeFromService)
		}
		
		actions := api.Group("/actions")
		{
			actions.GET("", actionHandler.GetActions)
			actions.GET("/:id", actionHandler.GetAction)
			actions.GET("/service/:serviceId", actionHandler.GetActionsByService)
			actions.GET("/user/available", actionHandler.GetUserActions)
		}
		
		reactions := api.Group("/reactions")
		{
			reactions.GET("", reactionHandler.GetReactions)
			reactions.GET("/:id", reactionHandler.GetReaction)
			reactions.GET("/service/:serviceId", reactionHandler.GetReactionsByService)
			reactions.GET("/user/available", reactionHandler.GetUserReactions)
		}
		
		areas := api.Group("/areas")
		{
			areas.POST("", areaHandler.CreateArea)
			areas.GET("", areaHandler.GetAreas)
			areas.GET("/:id", areaHandler.GetArea)
			areas.PUT("/:id", areaHandler.UpdateArea)
			areas.DELETE("/:id", areaHandler.DeleteArea)
			areas.GET("/:id/executions", areaHandler.GetAreaExecutions)
			areas.POST("/:id/trigger", areaHandler.TriggerArea)
			areas.PUT("/:id/favorite", areaHandler.ToggleFavorite)
			areas.GET("/:id/params", areaHandler.GetAreaParams)
			areas.PUT("/:id/params", areaHandler.UpdateAreaParams)
		}

		params := api.Group("/params")
		{
			params.GET("/actions/:id", areaParamsHandler.GetActionParams)
			params.GET("/reactions/:id", areaParamsHandler.GetReactionParams)
			params.POST("/actions/:id/validate", areaParamsHandler.ValidateActionParams)
			params.POST("/reactions/:id/validate", areaParamsHandler.ValidateReactionParams)
		}
		
		hooks := api.Group("/hooks")
		{
			hooks.POST("/area/:areaId", hookHandler.CreateHook)
			hooks.GET("", hookHandler.GetHooks)
			hooks.GET("/:id", hookHandler.GetHook)
			hooks.PUT("/:id", hookHandler.UpdateHook)
			hooks.DELETE("/:id", hookHandler.DeleteHook)
			hooks.GET("/:id/executions", hookHandler.GetHookExecutions)
		}
		
		system := api.Group("/system")
		{
			system.GET("/status", hookHandler.GetSystemStatus)
		}
		
		connections := api.Group("/connections")
		{
			connections.GET("", oauthConnectionsHandler.GetUserConnections)
			connections.POST("/google", oauthConnectionsHandler.ConnectGoogle)
			connections.POST("/discord", oauthConnectionsHandler.ConnectDiscord)
			connections.POST("/outlook", oauthConnectionsHandler.ConnectOutlook)
			connections.POST("/github", oauthConnectionsHandler.ConnectGitHub)
			connections.POST("/spotify", oauthConnectionsHandler.ConnectSpotify)
			connections.POST("/dropbox", oauthConnectionsHandler.ConnectDropbox)
			connections.POST("/notion", oauthConnectionsHandler.ConnectNotion)
			connections.POST("/x", oauthConnectionsHandler.ConnectX)
			connections.POST("/trello", oauthConnectionsHandler.ConnectTrello)
			connections.POST("/linkedin", oauthConnectionsHandler.ConnectLinkedIn)
			connections.POST("/twitch", oauthConnectionsHandler.ConnectTwitch)
      connections.POST("/reddit", oauthConnectionsHandler.ConnectReddit)
      connections.POST("/gitlab", oauthConnectionsHandler.ConnectGitLabService)
      connections.POST("/todoist", oauthConnectionsHandler.ConnectTodoist)
      connections.GET("/todoist/projects", oauthConnectionsHandler.GetTodoistProjects)
      connections.GET("/todoist/tasks", oauthConnectionsHandler.GetTodoistTasks)
      connections.DELETE("/:service", oauthConnectionsHandler.DisconnectService)
      connections.GET("/:service/status", oauthConnectionsHandler.CheckConnection)
      connections.POST("/dribbble", oauthConnectionsHandler.ConnectDribbble)
		}


		admin := api.Group("/admin")
		admin.Use(middleware.AdminMiddleware())
		{
			admin.GET("/users", adminHandler.GetUsers)
			admin.GET("/users/:id", adminHandler.GetUser)
			admin.PUT("/users/:id", adminHandler.UpdateUser)
			admin.DELETE("/users/:id", adminHandler.DeleteUser)
			admin.POST("/users", adminHandler.CreateAdminUser)
			admin.GET("/stats", adminHandler.GetSystemStats)
			admin.GET("/users/:id/areas", adminHandler.GetUserAreas)
			admin.GET("/users/:id/executions", adminHandler.GetUserExecutions)
			admin.GET("/webhooks/logs", webhookHandler.GetWebhookLogs)
		}
	}

	return router
}
