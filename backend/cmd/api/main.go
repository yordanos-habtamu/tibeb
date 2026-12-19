package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/database"
	"github.com/tibeb/backend/internal/handlers"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/pdf"
	"github.com/tibeb/backend/internal/services"
	"github.com/tibeb/backend/internal/storage"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	if cfg.DatabaseURLUnpooled != "" && cfg.DatabaseURLUnpooled != cfg.DatabaseURL {
		migrateDB, err := database.Connect(cfg.DatabaseURLUnpooled)
		if err != nil {
			log.Fatalf("unpooled database connection for migration failed: %v", err)
		}
		if err := database.Migrate(migrateDB); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}
		if sqlDB, err := migrateDB.DB(); err == nil {
			_ = sqlDB.Close()
		}
	} else {
		if err := database.Migrate(db); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}
	}
	database.Seed(db)
	services.SyncChapaFromEnv(db, cfg)

	store, err := storage.New(cfg)
	if err != nil {
		log.Fatalf("storage initialization failed: %v", err)
	}

	pdfRenderer := pdf.NewRenderer(store)

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	allowedOrigins := []string{
		cfg.FrontendURL,
		"http://localhost:3000",
		"http://127.0.0.1:3000",
	}
	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Disposition", "Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Serve local uploaded images when not using R2
	r.Static("/uploads", cfg.UploadDir)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "tibeb-api", "time": time.Now().UTC()})
	})

	authH := handlers.NewAuthHandler(db, cfg)
	userH := &handlers.UserHandler{DB: db, Cfg: cfg}
	articleH := &handlers.ArticleHandler{DB: db, Cfg: cfg}
	circleH := &handlers.CircleHandler{DB: db, Cfg: cfg}
	collectionH := &handlers.CollectionHandler{DB: db, Cfg: cfg}
	pdfH := &handlers.PDFHandler{DB: db, Cfg: cfg, Renderer: pdfRenderer}
	mediaH := &handlers.MediaHandler{Storage: store, Cfg: cfg}
	adminH := &handlers.AdminHandler{DB: db, Cfg: cfg}
	subH := &handlers.SubscriptionHandler{DB: db, Cfg: cfg}
	payH := &handlers.PaymentHandler{DB: db, Cfg: cfg}

	api := r.Group("/api/v1")
	{
		// Public Auth
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/login", authH.Login)
		api.POST("/auth/refresh", authH.Refresh)
		api.POST("/auth/logout", authH.Logout)
		api.POST("/auth/forgot-password", authH.ForgotPassword)
		api.POST("/auth/reset-password", authH.ResetPassword)
		api.GET("/auth/google", authH.GoogleLogin)
		api.GET("/auth/google/callback", authH.GoogleCallback)
		api.POST("/payments/webhooks/:code", payH.HandleWebhook)

		// Public + Optional-Auth Discovery
		opt := api.Group("", middleware.OptionalAuth(db, cfg))
		{
			opt.GET("/topics", userH.ListTopics)
			opt.GET("/payments/methods", payH.ListPublicMethods)
			opt.GET("/payments/checkouts/:reference", payH.VerifyCheckout)
			opt.GET("/feed", articleH.GetFeed)
			opt.GET("/articles", articleH.GetFeed)
			opt.GET("/articles/:id", articleH.GetBySlug)
			opt.GET("/articles/:id/comments", circleH.ListArticleComments)
			opt.GET("/users/:username", userH.GetPublicProfile)
			opt.GET("/writers/suggested", userH.SuggestedWriters)
			opt.GET("/writers/:username/plan", subH.GetWriterPlan)
			opt.GET("/circles", circleH.ListCircles)
			opt.GET("/channels/:channelId/threads", circleH.ListThreads)
			opt.GET("/threads/:id/comments", circleH.ListThreadComments)
			opt.GET("/collections", collectionH.ListCollections)
			opt.GET("/pdf-templates", pdfH.ListTemplates)
			opt.POST("/pdf-templates/preview", pdfH.PreviewTemplate)
			opt.POST("/newsletters/export", pdfH.ExportNewsletter)
		}

		// Authenticated User Routes (all roles including Reader)
		authed := api.Group("", middleware.RequireAuth(db, cfg))
		{
			authed.POST("/auth/verify-email", authH.VerifyEmail)
			authed.GET("/auth/sessions", authH.ListSessions)
			authed.DELETE("/auth/sessions/:id", authH.RevokeSession)

			authed.GET("/me", userH.GetMe)
			authed.POST("/me/onboarding", userH.CompleteOnboarding)
			authed.PATCH("/me/profile", userH.UpdateProfile)
			authed.PATCH("/me/roles", userH.UpdateRoles)
			authed.PATCH("/me/preferences", userH.UpdatePreferences)
			authed.GET("/me/bookmarks", articleH.ListMyBookmarks)
			authed.GET("/studio/overview", userH.StudioOverview)
			authed.GET("/studio/analytics", subH.GetWriterAnalytics)
			authed.GET("/studio/earnings", subH.GetWriterEarnings)
			authed.PATCH("/studio/plan", subH.UpdateWriterPlan)
			authed.GET("/studio/payout-account", payH.GetMyPayoutAccount)
			authed.PATCH("/studio/payout-account", payH.UpdateMyPayoutAccount)
			authed.POST("/payments/checkout", payH.StartCheckout)

			authed.POST("/users/:username/follow", userH.ToggleFollow)
			authed.POST("/writers/:username/subscribe", subH.SubscribeToWriter)
			authed.POST("/writers/:username/unsubscribe", subH.UnsubscribeFromWriter)

			// Reader interactions
			authed.POST("/articles/:id/react", articleH.ToggleReaction)
			authed.POST("/articles/:id/bookmark", articleH.ToggleBookmark)
			authed.POST("/articles/:id/highlights", articleH.CreateHighlight)
			authed.DELETE("/articles/:id/highlights/:hid", articleH.DeleteHighlight)
			authed.POST("/articles/:id/comments", circleH.CreateArticleComment)

			// Circle participation
			authed.POST("/circles/:slug/join", circleH.ToggleJoinCircle)
			authed.POST("/channels/:channelId/threads", circleH.CreateThread)
			authed.POST("/threads/:id/upvote", circleH.ToggleThreadUpvote)
			authed.POST("/threads/:id/comments", circleH.CreateThreadComment)
			authed.POST("/comments/:id/upvote", circleH.ToggleCommentUpvote)

			// Custom PDF Print Templates (any signed-in user can create, edit, clone, and print!)
			authed.POST("/pdf-templates", pdfH.CreateTemplate)
			authed.PATCH("/pdf-templates/:id", pdfH.UpdateTemplate)
			authed.POST("/pdf-templates/:id/clone", pdfH.CloneTemplate)
			authed.DELETE("/pdf-templates/:id", pdfH.DeleteTemplate)
			authed.GET("/newsletters/history", pdfH.ListHistory)
			authed.GET("/newsletters/:id/download", pdfH.RedownloadExport)

			// Media uploads
			authed.POST("/media/upload", mediaH.Upload)
			authed.POST("/media/presign", mediaH.Presign)

			// Writer routes (users holding 'writer' or 'admin' role)
			writer := authed.Group("", middleware.RequireAnyRole(models.RoleWriter))
			{
				writer.POST("/articles", articleH.CreateArticle)
				writer.PATCH("/articles/:id", articleH.UpdateArticle)
				writer.PATCH("/articles/:id/audience", articleH.UpdateAudience)
				writer.DELETE("/articles/:id", articleH.DeleteArticle)
			}

			// Curator / Writer circle & collection creation
			curator := authed.Group("", middleware.RequireAnyRole(models.RoleCurator, models.RoleWriter))
			{
				curator.POST("/circles", circleH.CreateCircle)
				curator.POST("/circles/:slug/channels", circleH.CreateChannel)
			}

			collections := authed.Group("", middleware.RequireAnyRole(models.RoleCurator))
			{
				collections.POST("/collections", collectionH.CreateCollection)
				collections.POST("/collections/:id/items", collectionH.AddItem)
				collections.DELETE("/collections/:id/items/:articleId", collectionH.RemoveItem)
				collections.DELETE("/collections/:id", collectionH.DeleteCollection)
			}

			// Admin routes (strictly controlled via ADMIN_USERNAMES in .env)
			admin := authed.Group("/admin", middleware.RequireAdmin())
			{
				admin.GET("/stats", adminH.Stats)
				admin.GET("/overview", adminH.Overview)
				admin.GET("/writers", adminH.ListWriters)
				admin.GET("/writers/:id/analytics", adminH.GetWriterDetail)
				admin.POST("/writers/:id/payout", adminH.RecordWriterPayout)
				admin.GET("/transactions", adminH.ListTransactions)
				admin.GET("/articles", adminH.ListArticles)
				admin.PATCH("/articles/:id", adminH.UpdateArticle)
				admin.DELETE("/articles/:id", adminH.DeleteArticle)
				admin.GET("/users", adminH.ListUsers)
				admin.PATCH("/users/:id/roles", adminH.UpdateUserRoles)
				admin.PATCH("/users/:id/status", adminH.UpdateUserStatus)
				admin.GET("/community", adminH.Community)
				admin.PATCH("/threads/:id", adminH.UpdateThread)
				admin.DELETE("/threads/:id", adminH.DeleteThread)
				admin.DELETE("/comments/:id", adminH.DeleteComment)
				admin.GET("/pdf-analytics", adminH.PDFAnalytics)
				admin.PATCH("/pdf-templates/:id", adminH.UpdateTemplate)
				admin.DELETE("/pdf-templates/:id", adminH.DeleteTemplate)
				admin.GET("/topics", adminH.ListTopics)
				admin.POST("/topics", adminH.CreateTopic)
				admin.DELETE("/topics/:id", adminH.DeleteTopic)
				admin.GET("/audit-logs", adminH.AuditLogs)

				// Admin Payment Gateways (Full CRUD + Encrypted Keys + Automated Payouts + Platform Treasury)
				admin.GET("/payments/settings", payH.GetSettings)
				admin.PATCH("/payments/settings", payH.UpdateSettings)
				admin.GET("/payments/gateways", payH.AdminListGateways)
				admin.POST("/payments/gateways", payH.AdminCreateGateway)
				admin.PATCH("/payments/gateways/:id", payH.AdminUpdateGateway)
				admin.DELETE("/payments/gateways/:id", payH.AdminDeleteGateway)
				admin.POST("/payments/gateways/:id/test", payH.AdminTestGateway)
				admin.GET("/payments/pending", payH.AdminListPendingCheckouts)
				admin.POST("/payments/checkouts/:id/approve", payH.AdminApproveCheckout)
				admin.POST("/payments/checkouts/:id/reject", payH.AdminRejectCheckout)
				admin.POST("/payments/payouts/run", payH.AdminRunPayoutSweep)
				admin.POST("/payments/payouts/:id/retry", payH.AdminRetryPayout)
				admin.GET("/payments/platform-revenue", payH.AdminPlatformRevenue)
				admin.POST("/payments/platform-revenue/sweep", payH.AdminSweepPlatformRevenue)
				admin.GET("/payments/webhooks", payH.AdminListWebhooks)
			}
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	services.StartScheduledPublisher(ctx, db)
	services.StartAutomatedPayoutWorker(ctx, db, cfg)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Tibeb API listening on :%s (env=%s)", cfg.Port, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down Tibeb API...")
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
