package main

import (
	"log"

	"giveandget/internal/config"
	"giveandget/internal/database"
	"giveandget/internal/handlers"
	"giveandget/internal/matching"
	"giveandget/internal/middleware"
	ws "giveandget/internal/websocket"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if err := database.Connect(cfg.DatabaseURL); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	hub := ws.NewHub()
	ws.DefaultHub = hub
	go hub.Run()

	engine := matching.NewEngine()

	authH := &handlers.AuthHandler{Config: cfg}
	eventH := &handlers.EventHandler{}
	giveH := &handlers.GiveHandler{}
	getH := &handlers.GetHandler{}
	catH := &handlers.CategoryHandler{}
	matchH := &handlers.MatchingHandler{Engine: engine}
	exchangeH := &handlers.ExchangeHandler{}
	notifH := &handlers.NotificationHandler{}
	safetyH := &handlers.SafetyHandler{}
	orgH := &handlers.OrganizerHandler{}
	adminH := &handlers.AdminHandler{}

	r := gin.Default()
	r.Use(middleware.CORSMiddleware(), gin.Recovery())

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "giveandget-api",
			"version": "1.0.0",
			"status":  "running",
			"docs":    "/health",
			"endpoints": gin.H{
				"auth":         "/api/auth/*",
				"profile":      "/api/profile",
				"events":       "/api/events/*",
				"gives":        "/api/gives",
				"gets":         "/api/gets",
				"matches":      "/api/matches/*",
				"exchanges":    "/api/exchanges/*",
				"connections":  "/api/connections",
				"notifications": "/api/notifications/*",
				"reports":      "/api/reports",
				"blocks":       "/api/blocks/*",
				"dashboard":    "/api/events/:id/dashboard",
				"websocket":    "/ws?user_id=:id",
			},
		})
	})

	r.GET("/ws", func(c *gin.Context) {
		ws.HandleWebSocket(hub)(c.Writer, c.Request)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "giveandget-api"})
	})

	api := r.Group("/api")
	{
		api.POST("/auth/send-otp", authH.SendOTP)
		api.POST("/auth/verify-otp", authH.VerifyOTP)
		api.POST("/auth/google", authH.GoogleAuth)
		api.POST("/auth/apple", authH.AppleAuth)
		api.POST("/auth/register", authH.RegisterPassword)
		api.POST("/auth/login", authH.LoginPassword)
		api.POST("/auth/guest", authH.GuestAccess)

		api.GET("/categories", catH.ListCategories)
		api.GET("/events", eventH.List)
		api.GET("/events/:id", eventH.Get)
	}

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		protected.GET("/profile", authH.GetProfile)
		protected.PUT("/profile", authH.UpdateProfile)
		protected.POST("/profile/become-organizer", authH.BecomeOrganizer)
		protected.POST("/profile/accept-privacy", authH.AcceptPrivacy)

		protected.POST("/events", eventH.Create)
		protected.GET("/events/my", eventH.MyEvents)
		protected.PUT("/events/:id", eventH.Update)
		protected.PATCH("/events/:id/status", eventH.UpdateStatus)
		protected.POST("/events/join", eventH.Join)
		protected.POST("/events/:id/leave", eventH.Leave)
		protected.GET("/events/:id/participants", eventH.Participants)
		protected.POST("/events/:id/approve/:userId", eventH.ApproveParticipant)
		protected.GET("/events/:id/readiness", eventH.Readiness)

		protected.POST("/gives", giveH.Create)
		protected.GET("/events/:id/gives", giveH.ListByEvent)
		protected.PUT("/gives/:id", giveH.Update)
		protected.DELETE("/gives/:id", giveH.Delete)

		protected.POST("/gets", getH.Create)
		protected.GET("/events/:id/gets", getH.ListByEvent)
		protected.PUT("/gets/:id", getH.Update)
		protected.DELETE("/gets/:id", getH.Delete)

		protected.POST("/events/:id/matching/start", matchH.StartRound)
		protected.GET("/events/:id/matches", matchH.MyMatches)
		protected.POST("/matches/:id/respond", matchH.Respond)

		protected.POST("/matches/:id/exchange/start", exchangeH.StartExchange)
		protected.POST("/exchanges/:id/end", exchangeH.EndExchange)
		protected.POST("/exchanges/:id/feedback", exchangeH.SubmitFeedback)
		protected.POST("/exchanges/:id/share-contacts", exchangeH.ShareContacts)
		protected.GET("/connections", exchangeH.GetConnections)

		protected.GET("/notifications", notifH.List)
		protected.POST("/notifications/:id/read", notifH.MarkRead)
		protected.POST("/notifications/read-all", notifH.MarkAllRead)

		protected.POST("/reports", safetyH.Report)
		protected.POST("/blocks", safetyH.Block)
		protected.DELETE("/blocks/:userId", safetyH.Unblock)
		protected.DELETE("/account", safetyH.DeleteAccount)

		org := protected.Group("")
		org.Use(middleware.OrganizerOnly())
		{
			org.GET("/events/:id/dashboard", orgH.Dashboard)
			org.POST("/events/:id/announcement", orgH.Announcement)
		}

		admin := protected.Group("/admin")
		admin.Use(middleware.AdminOnly())
		{
			admin.GET("/dashboard", adminH.Dashboard)
			admin.GET("/reports", adminH.ListReports)
			admin.POST("/reports/:id/resolve", adminH.ResolveReport)
		}
	}

	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
