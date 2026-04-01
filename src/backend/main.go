package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"cleardata/config"
	"cleardata/handlers"
	"cleardata/middleware"
	"cleardata/repository"
	"cleardata/services"
)

func main() {
	// Load .env file first so all subsequent os.Getenv calls see the values.
	if err := godotenv.Load(".env"); err != nil {
		log.Println("WARNING: .env file not found, relying on environment variables")
	}

	// Load and validate config at startup so misconfiguration fails fast.
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("FATAL: failed to load config: %v", err)
	}

	// Resolve frontend dist path via config helper (reads CLEARDATA_FRONTEND_DIST).
	distPath := config.FrontendDistPath()

	// Initialise dependencies.
	repo := repository.NewExcelRepository(cfg)
	backupSvc := services.NewBackupService(cfg, repo)
	logSvc := services.NewLogService()
	searchSvc := services.NewSearchService(cfg, repo)
	aiProvider := services.NewAnthropicProvider(config.AnthropicAPIKey())

	crudHandler := handlers.NewCRUDHandler(cfg, repo, backupSvc, logSvc)
	aiHandler := handlers.NewAIHandler(cfg, repo, searchSvc, aiProvider)

	router := gin.Default()

	// ── CORS middleware ───────────────────────────────────────────────────────
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// ── Public routes ────────────────────────────────────────────────────────
	router.POST("/api/auth/login", handlers.Login)
	router.POST("/api/auth/change-password", middleware.JWTAuth(), handlers.ChangePassword)

	// ── Protected routes (JWT required) ─────────────────────────────────────
	protected := router.Group("/api")
	protected.Use(middleware.JWTAuth())
	{
		// Config introspection.
		protected.GET("/config", func(c *gin.Context) {
			c.JSON(200, cfg)
		})

		// Dashboard.
		protected.GET("/dashboard", crudHandler.Dashboard)

		// CRUD routes — sheet name is dynamic via :sheet param.
		protected.GET("/sheets/:sheet/rows", crudHandler.ListRows)
		protected.GET("/sheets/:sheet/rows/:pk", crudHandler.GetRow)
		protected.GET("/sheets/:sheet/logs/:pk", crudHandler.GetRowLogs)
		protected.POST("/sheets/:sheet/rows", crudHandler.CreateRow)
		protected.PUT("/sheets/:sheet/rows/:pk", crudHandler.UpdateRow)
		protected.DELETE("/sheets/:sheet/rows/:pk", crudHandler.DeleteRow)

		// Global search.
		protected.GET("/search", handlers.GlobalSearchHandler(searchSvc))

		// AI chat.
		protected.POST("/ai/chat", aiHandler.Chat)
	}

	// ── Static frontend (SPA) ────────────────────────────────────────────────
	// Serve compiled React assets.
	router.Static("/assets", distPath+"/assets")
	router.StaticFile("/favicon.ico", distPath+"/favicon.ico")

	// SPA fallback — all unmatched non-/api routes serve index.html so that
	// React Router handles client-side navigation.
	router.NoRoute(func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.File(distPath + "/index.html")
		}
	})

	// ── Startup logging ──────────────────────────────────────────────────────
	fmt.Println("ClearData backend starting on http://localhost:8080")
	fmt.Printf("  Config loaded: %d sheet(s) from %s\n", len(cfg.Sheets), cfg.TargetExcelPath)
	fmt.Printf("  Frontend: serving from %s\n", distPath)
	fmt.Println("  API: POST /api/auth/login | GET /api/config | GET /api/dashboard")
	fmt.Println("       GET|POST /api/sheets/:sheet/rows | GET|PUT|DELETE /api/sheets/:sheet/rows/:pk")
	fmt.Println("       GET /api/search | POST /api/ai/chat")

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("FATAL: server failed to start: %v", err)
	}
}
