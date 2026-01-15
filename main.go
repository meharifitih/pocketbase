package main

import (
	"log"

	"github.com/getstream/freelance-marketplace/config"
	"github.com/getstream/freelance-marketplace/database"
	"github.com/getstream/freelance-marketplace/handlers"
	"github.com/getstream/freelance-marketplace/middleware"
	"github.com/getstream/freelance-marketplace/repository"
	"github.com/getstream/freelance-marketplace/services"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize database
	db, err := database.NewDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize Redis for rate limiting
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	proposalRepo := repository.NewProposalRepository(db)
	milestoneRepo := repository.NewMilestoneRepository(db)
	chatRepo := repository.NewChatChannelRepository(db)

	// Initialize services
	streamService, err := services.NewStreamService(cfg, chatRepo)
	if err != nil {
		log.Fatal("Failed to initialize Stream service:", err)
	}

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userRepo, cfg)
	projectHandler := handlers.NewProjectHandler(projectRepo)
	proposalHandler := handlers.NewProposalHandler(proposalRepo, projectRepo)
	milestoneHandler := handlers.NewMilestoneHandler(milestoneRepo, projectRepo)
	chatHandler := handlers.NewChatHandler(streamService, projectRepo, proposalRepo, chatRepo)
	videoHandler := handlers.NewVideoHandler(streamService, projectRepo, proposalRepo)

	// Setup router
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.LoggingMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Public routes
	api := router.Group("/api/v1")
	{
		api.POST("/auth/signup", authHandler.Signup)
		api.POST("/auth/login", authHandler.Login)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg))
	protected.Use(middleware.NewRateLimiter(redisClient).RateLimitMiddleware())
	{
		// Projects
		protected.GET("/projects", projectHandler.List)
		protected.POST("/projects", projectHandler.Create)
		protected.GET("/projects/:id", projectHandler.GetByID)
		protected.PUT("/projects/:id", projectHandler.Update)
		protected.DELETE("/projects/:id", projectHandler.Delete)

		// Proposals
		protected.POST("/proposals", proposalHandler.Create)
		protected.GET("/proposals/:id", proposalHandler.GetByID)
		protected.GET("/projects/:project_id/proposals", proposalHandler.ListByProject)
		protected.GET("/proposals/my", proposalHandler.ListByFreelancer)
		protected.PUT("/proposals/:id/status", proposalHandler.UpdateStatus)
		protected.DELETE("/proposals/:id", proposalHandler.Delete)

		// Milestones
		protected.POST("/milestones", milestoneHandler.Create)
		protected.GET("/milestones/:id", milestoneHandler.GetByID)
		protected.GET("/projects/:project_id/milestones", milestoneHandler.ListByProject)
		protected.PUT("/milestones/:id", milestoneHandler.Update)
		protected.DELETE("/milestones/:id", milestoneHandler.Delete)

		// Chat
		protected.GET("/chat/token", chatHandler.GetToken)
		protected.POST("/chat/channels", chatHandler.CreateChannel)
		protected.POST("/chat/channels/:channel_id/messages", chatHandler.SendMessage)
		protected.GET("/chat/channels/:channel_id/messages", chatHandler.GetMessages)

		// Video/Audio Calls
		protected.GET("/video/token", videoHandler.GetCallToken)
		protected.POST("/video/calls", videoHandler.CreateCall)
	}

	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
