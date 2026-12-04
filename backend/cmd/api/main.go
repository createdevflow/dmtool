// main.go — DMTool v2.0 entry point.
// Initialises config, DB, background workers, and the Gin HTTP server.
package main

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"backend/internal/config"
	"backend/internal/db"
	"backend/internal/handlers"
	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/repository"
	"backend/internal/services"
	"backend/internal/services/entitlements"
	"backend/internal/utils"
	"backend/internal/workers"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"gorm.io/gorm"
)

func main() {
	// ── 1. Load configuration ───────────────────────────────────────────────
	cfg := config.Load()

	// Propagate APP_ENV to the OS environment so middleware (rate limiter,
	// etc.) can read it via os.Getenv — viper's internal state is not
	// visible to os.Getenv.
	os.Setenv("APP_ENV", cfg.AppEnv)

	// ── 2. Parse RS256 key pair ─────────────────────────────────────────────
	privateKey, publicKey := loadRSAKeys(cfg)

	// ── 3. Initialise database ──────────────────────────────────────────────
	isDev := cfg.AppEnv == "development"
	database := db.Init(cfg.DatabaseURL, isDev)

	// ── 4. Build repositories (dependency injection) ────────────────────────
	userRepo := repository.NewUserRepository(database)
	projectRepo := repository.NewProjectRepository(database)
	tokenRepo := repository.NewRefreshTokenRepository(database)
	metricRepo := repository.NewMetricRepository(database)
	oauthRepo := repository.NewOAuthRepository(database)
	seoRepo := repository.NewSEORepository(database)
	insightRepo := repository.NewInsightRepository(database)
	taskRepo := repository.NewTaskRepository(database)
	subscriptionRepo := repository.NewSubscriptionRepository(database)
	planRepo := repository.NewPlanRepository(database)
	auditRepo := repository.NewAdminAuditLogRepository(database)
	prefRepo := repository.NewUserPreferenceRepository(database)
	activityRepo := repository.NewUserActivityRepository(database)

	entitlementsSvc := entitlements.New(database, subscriptionRepo, planRepo, projectRepo)

	encKey := utils.EncryptionKeyFromString(cfg.EncryptionKey)

	dataForSEOService := services.NewDataForSEOService(cfg.DataForSEOLogin, cfg.DataForSEOPassword)
	rapidAPIService := services.NewRapidAPIService(cfg.RapidAPIKey)

	// Deprecated OAuth services (kept for legacy interfaces but with dummy impl if needed,
	// or we can remove them if we refactor all routes)
	// We'll replace them below.
	crawlerService := services.NewSEOCrawlerService(cfg.PageSpeedAPIKey)
	keywordService := services.NewKeywordService()
	socialScraperService := services.NewSocialScraperService()
	metaService := services.NewMetaService()
	linkedinService := services.NewLinkedinService()

	var openaiService services.OpenAIService
	if cfg.OpenAIAPIKey != "" {
		openaiService = services.NewOpenAIService(cfg.OpenAIAPIKey)
	} else {
		log.Println("[main] No OPENAI_API_KEY — AI insights will use rule-based engine")
	}

	if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
		log.Fatalf("[main] failed to create upload directory: %v", err)
	}
	gscOAuthConfig := &oauth2.Config{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.FrontendURL + "/integrations/callback",
		Endpoint:     google.Endpoint,
		Scopes:       []string{"https://www.googleapis.com/auth/webmasters.readonly"},
	}
	gscService := services.NewGSCService(gscOAuthConfig)

	metaOAuthConfig := &oauth2.Config{
		ClientID:     cfg.MetaAppID,
		ClientSecret: cfg.MetaAppSecret,
		RedirectURL:  cfg.FrontendURL + "/integrations/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://www.facebook.com/v19.0/dialog/oauth",
			TokenURL: "https://graph.facebook.com/v19.0/oauth/access_token",
		},
		Scopes: []string{"instagram_basic", "instagram_manage_insights", "pages_show_list", "pages_read_engagement", "pages_manage_posts", "pages_manage_metadata", "instagram_content_publish"},
	}

	linkedinOAuthConfig := &oauth2.Config{
		ClientID:     cfg.LinkedinClientID,
		ClientSecret: cfg.LinkedinClientSecret,
		RedirectURL:  cfg.FrontendURL + "/integrations/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://www.linkedin.com/oauth/v2/authorization",
			TokenURL: "https://www.linkedin.com/oauth/v2/accessToken",
		},
		Scopes: strings.Split(strings.TrimSpace(cfg.LinkedinScopes), ","),
	}

	// ── 5. Start background workers ─────────────────────────────────────────
	go workers.StartMetricsSyncer(database, projectRepo, metricRepo, oauthRepo, seoRepo, gscService, metaService, encKey, cfg)
	go workers.StartCalendarPublisher(taskRepo, projectRepo, oauthRepo, metaService, linkedinService, encKey, cfg)
	go workers.StartHealthScorer(projectRepo, crawlerService)
	go workers.StartInsightGenerator(database, projectRepo, metricRepo, insightRepo, openaiService, cfg)

	// ── 6. Build Gin router ─────────────────────────────────────────────────
	if !isDev {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Middleware stack
	r.Use(middleware.Recover())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.Logger())
	r.Use(middleware.RateLimitAPI())
	r.Static("/uploads", filepath.Clean(cfg.UploadDir))

	// ── 7. Health check (public) ─────────────────────────────────────────────
	startTime := time.Now()
	r.GET("/health", func(c *gin.Context) {
		dbStatus := "ok"
		httpStatus := http.StatusOK
		if err := db.Ping(database); err != nil {
			dbStatus = "error"
			httpStatus = http.StatusServiceUnavailable
		}
		c.JSON(httpStatus, gin.H{
			"status":  dbStatus,
			"db":      dbStatus,
			"version": cfg.Version,
			"uptime":  time.Since(startTime).Round(time.Second).String(),
		})
	})

	// Public SEO audit (no auth required — for landing page demo)
	seoHandlerPublic := handlers.NewSEOHandler(projectRepo, seoRepo, oauthRepo, dataForSEOService, crawlerService, keywordService, encKey)
	r.GET("/api/public/seo-audit", seoHandlerPublic.PublicAudit)
	authGroup := r.Group("/api/auth")
	authGroup.Use(middleware.RateLimitAuth())
	registerAuthRoutes(authGroup, database, userRepo, tokenRepo, projectRepo, subscriptionRepo, activityRepo, privateKey, publicKey, encKey, cfg)

	// Public plans endpoint (no auth — pricing page)
	r.GET("/api/plans", handlers.NewPlansHandler(planRepo).List)

	// ── 9. Protected API routes ──────────────────────────────────────────────
	api := r.Group("/api")
	api.Use(middleware.JWTAuth(publicKey))
	api.Use(middleware.RejectDisabled(userRepo))

	registerProjectRoutes(api, projectRepo, database, encKey, metricRepo, oauthRepo, seoRepo, dataForSEOService, rapidAPIService, crawlerService, entitlementsSvc)
	registerDashboardRoutes(api, projectRepo, metricRepo, insightRepo, seoRepo, taskRepo)
	registerSEORoutes(api, projectRepo, seoRepo, oauthRepo, dataForSEOService, crawlerService, keywordService, encKey, openaiService)
	registerSocialRoutes(api, projectRepo, oauthRepo, metricRepo, seoRepo, taskRepo, repository.NewSocialToolkitRepository(database), rapidAPIService, socialScraperService, metaService, linkedinService, cfg.MetaPageAccessToken, os.Getenv("LINKEDIN_ACCESS_TOKEN"), encKey)
	registerContentRoutes(api, projectRepo, insightRepo, openaiService, cfg)
	registerTaskRoutes(api, insightRepo)
	registerSystemRoutes(api, projectRepo, taskRepo, cfg)
	registerSyncRoutes(api, projectRepo, metricRepo, oauthRepo, seoRepo, gscService, metaService, linkedinService, keywordService, crawlerService, encKey, cfg.MetaPageAccessToken, os.Getenv("LINKEDIN_ACCESS_TOKEN"))
	registerIntegrationRoutes(api, projectRepo, oauthRepo, gscOAuthConfig, metaOAuthConfig, linkedinOAuthConfig, encKey, cfg)
	registerBillingRoutes(api, database, userRepo, subscriptionRepo, planRepo, projectRepo, entitlementsSvc)
	registerAdminRoutes(api, database, userRepo, subscriptionRepo, planRepo, auditRepo, projectRepo, activityRepo, privateKey, dataForSEOService.Configured(), cfg.OpenAIAPIKey != "", cfg.RapidAPIKey != "")
	r.POST("/api/billing/webhook", handlers.NewBillingHandler(database, userRepo, subscriptionRepo, planRepo, projectRepo, entitlementsSvc).Webhook)
	// User preferences (phase 3): read/update dashboard_mode.
	prefsHandler := handlers.NewPreferencesHandler(prefRepo)
	api.GET("/users/me/preferences", prefsHandler.Get)
	api.PATCH("/users/me/preferences", prefsHandler.UpdateMode)
	// ── 10. Start server ─────────────────────────────────────────────────────
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("🚀 DMTool v%s starting on %s [%s mode]", cfg.Version, addr, cfg.AppEnv)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// loadRSAKeys parses PEM-encoded RSA keys from config.
func loadRSAKeys(cfg *config.Config) (*rsa.PrivateKey, *rsa.PublicKey) {
	if cfg.JWTPrivateKeyPEM == "" || cfg.JWTPublicKeyPEM == "" {
		if cfg.AppEnv == "development" {
			log.Println("[jwt] Using stable dev key pair (consistent across restarts)")
			cfg.JWTPrivateKeyPEM = utils.DevPrivateKey
			cfg.JWTPublicKeyPEM = utils.DevPublicKey
		} else {
			log.Fatal("[jwt] JWT_PRIVATE_KEY and JWT_PUBLIC_KEY are required in production")
		}
	}

	privBlock, _ := pem.Decode([]byte(cfg.JWTPrivateKeyPEM))
	if privBlock == nil {
		log.Fatal("[jwt] Failed to decode JWT_PRIVATE_KEY PEM block")
	}

	var privateKey *rsa.PrivateKey
	if key, err := x509.ParsePKCS1PrivateKey(privBlock.Bytes); err == nil {
		privateKey = key
	} else if key, err2 := x509.ParsePKCS8PrivateKey(privBlock.Bytes); err2 == nil {
		var ok bool
		privateKey, ok = key.(*rsa.PrivateKey)
		if !ok {
			log.Fatal("[jwt] Private key is not RSA")
		}
	} else {
		log.Fatalf("[jwt] Failed to parse private key: %v", err)
	}

	pubBlock, _ := pem.Decode([]byte(cfg.JWTPublicKeyPEM))
	if pubBlock == nil {
		log.Fatal("[jwt] Failed to decode JWT_PUBLIC_KEY PEM block")
	}
	pubInterface, err := x509.ParsePKIXPublicKey(pubBlock.Bytes)
	if err != nil {
		log.Fatalf("[jwt] Failed to parse public key: %v", err)
	}
	publicKey, ok := pubInterface.(*rsa.PublicKey)
	if !ok {
		log.Fatal("[jwt] Public key is not RSA")
	}

	return privateKey, publicKey
}

// ── Route registration ──────────────────────────────────────────────────────

func registerAuthRoutes(g *gin.RouterGroup, db *gorm.DB,
	userRepo repository.UserRepository,
	tokenRepo repository.RefreshTokenRepository,
	projectRepo repository.ProjectRepository,
	subscriptionRepo repository.SubscriptionRepository,
	activityRepo repository.UserActivityRepository,
	privKey *rsa.PrivateKey, pubKey *rsa.PublicKey,
	encKey []byte, cfg *config.Config) {

	h := handlers.NewAuthHandler(db, userRepo, tokenRepo, projectRepo, subscriptionRepo, activityRepo, privKey, pubKey, encKey, cfg)

	g.POST("/register", h.Register)
	g.POST("/login", h.Login)
	g.POST("/refresh", h.Refresh)
	g.POST("/logout", h.Logout)
	g.GET("/me", middleware.JWTAuth(pubKey), middleware.RejectDisabled(userRepo), h.Me)
	g.PATCH("/me", middleware.JWTAuth(pubKey), middleware.RejectDisabled(userRepo), h.UpdateMe)
}
func registerBillingRoutes(g *gin.RouterGroup, db *gorm.DB,
	userRepo repository.UserRepository,
	subRepo repository.SubscriptionRepository,
	planRepo repository.PlanRepository,
	projRepo repository.ProjectRepository,
	ent *entitlements.Service) {
	h := handlers.NewBillingHandler(db, userRepo, subRepo, planRepo, projRepo, ent)
	g.POST("/billing/trial", h.StartTrial)
	g.POST("/billing/subscribe", h.Subscribe)
	g.POST("/billing/cancel", h.Cancel)
	// GET /billing/me returns the resolved billing state for the
	// authenticated user (subscription + plan + usage). Phase 6 wired
	// the handler; phase 8 wires the route so the Topbar plan badge
	// can display the real plan name instead of hard-coded "Pro".
	g.GET("/billing/me", h.Me)
}

// registerAdminRoutes wires /api/admin/*. Stop impersonation stays
// outside the staff-permission group. If the Super Admin hard gate
// fails, RequireRole("admin") stays on and permission middleware is
// not applied (no lockout from a partial seed).
func registerAdminRoutes(g *gin.RouterGroup, database *gorm.DB,
	userRepo repository.UserRepository,
	subRepo repository.SubscriptionRepository,
	planRepo repository.PlanRepository,
	auditRepo repository.AdminAuditLogRepository,
	projRepo repository.ProjectRepository,
	activityRepo repository.UserActivityRepository,
	privKey *rsa.PrivateKey, dfsConfigured, openaiConfigured, rapidAPIConfigured bool) {
	h := handlers.NewAdminHandler(database, userRepo, subRepo, planRepo, auditRepo, projRepo, activityRepo, privKey)
	h.SetDataForSEOConfigured(dfsConfigured)
	h.SetOpenAIConfigured(openaiConfigured)
	h.SetRapidAPIConfigured(rapidAPIConfigured)
	g.POST("/admin/users/:id/stop-impersonation", middleware.AllowStopImpersonation(), h.StopImpersonation)

	gateErr := db.SuperAdminCatalogReady(database)
	usePerms := gateErr == nil
	if gateErr != nil {
		log.Printf("[admin] HARD GATE FAILED — keeping RequireRole: %v", gateErr)
	} else {
		log.Printf("[admin] hard gate ok — permission guard enabled")
	}

	admin := g.Group("/admin")
	if usePerms {
		admin.Use(middleware.LoadStaffPermissions(database))
	} else {
		admin.Use(middleware.RequireRole(models.RoleAdmin))
	}

	p := func(code string, fn gin.HandlerFunc) []gin.HandlerFunc {
		if usePerms {
			return []gin.HandlerFunc{middleware.RequirePermission(code), fn}
		}
		return []gin.HandlerFunc{fn}
	}
	any := func(fn gin.HandlerFunc, codes ...string) []gin.HandlerFunc {
		if usePerms {
			return append([]gin.HandlerFunc{middleware.RequireAnyPermission(codes...)}, fn)
		}
		return []gin.HandlerFunc{fn}
	}

	admin.GET("/me", p(models.PermAdminAccess, h.AdminMe)...)
	admin.GET("/roles", p(models.PermUsersRead, h.ListRoles)...)
	admin.GET("/permissions", p(models.PermRolesRead, h.ListPermissions)...)
	admin.POST("/roles", p(models.PermRolesWrite, h.CreateRole)...)
	admin.PATCH("/roles/:id", p(models.PermRolesWrite, h.UpdateRole)...)
	admin.DELETE("/roles/:id", p(models.PermRolesWrite, h.DeleteRole)...)
	admin.GET("/users", p(models.PermUsersRead, h.ListUsers)...)
	admin.GET("/users/export", p(models.PermUsersExport, h.ExportUsers)...)
	admin.GET("/users/:id", p(models.PermUsersRead, h.GetUser)...)
	admin.GET("/users/:id/units", p(models.PermUsersRead, h.UserUnits)...)
	admin.POST("/users/:id/plan", p(models.PermPlansWrite, h.AssignPlan)...)
	admin.GET("/users/:id/activity", p(models.PermUsersActivityRead, h.GetUserActivity)...)
	admin.GET("/subscription-info", p(models.PermUsersRead, h.SubscriptionInfo)...)
	admin.GET("/query-log", p(models.PermUsersActivityRead, h.QueryLog)...)
	admin.PATCH("/users/:id", p(models.PermUsersUpdate, h.UpdateUser)...)
	admin.POST("/users/:id/reset-password", p(models.PermUsersPasswordReset, h.ResetPassword)...)
	admin.POST("/users/:id/suspend", p(models.PermUsersSuspend, h.SuspendUser)...)
	admin.POST("/users/:id/unsuspend", p(models.PermUsersSuspend, h.UnsuspendUser)...)
	admin.POST("/users/:id/impersonate", p(models.PermUsersImpersonate, h.ImpersonateUser)...)
	admin.GET("/plans", p(models.PermPlansRead, h.ListPlans)...)
	admin.POST("/plans", p(models.PermPlansWrite, h.CreatePlan)...)
	admin.PATCH("/plans/:id", p(models.PermPlansWrite, h.UpdatePlan)...)
	admin.GET("/audit-log", p(models.PermAuditRead, h.ListAuditLog)...)
	admin.GET("/stats", any(h.Stats, models.PermStatsOverviewRead, models.PermStatsRevenueRead)...)
	admin.GET("/projects", p(models.PermProjectsRead, h.ListProjects)...)
	admin.GET("/projects/stats", p(models.PermProjectsRead, h.GetProjectStats)...)
	admin.GET("/projects/:id", p(models.PermProjectsRead, h.GetProject)...)
	admin.GET("/projects/:id/metrics", p(models.PermProjectsRead, h.GetProjectMetrics)...)
	admin.GET("/projects/:id/seo", p(models.PermProjectsRead, h.GetProjectSEO)...)
	admin.GET("/projects/:id/social", p(models.PermProjectsRead, h.GetProjectSocial)...)
	admin.GET("/platform/seo-health", p(models.PermPlatformSEORead, h.PlatformSEOHealth)...)
	admin.GET("/platform/social-health", p(models.PermPlatformSocialRead, h.PlatformSocialHealth)...)
	admin.GET("/platform/health", p(models.PermPlatformHealthRead, h.PlatformHealth)...)
	admin.GET("/integrations/status", p(models.PermIntegrationsRead, h.IntegrationsStatus)...)
}
func registerProjectRoutes(g *gin.RouterGroup, projectRepo repository.ProjectRepository, database *gorm.DB, encKey []byte,
	metricRepo repository.MetricRepository, oauthRepo repository.OAuthRepository, seoRepo repository.SEORepository,
	dataForSEOSvc services.DataForSEOService, rapidAPISvc services.RapidAPIService, crawler services.SEOCrawlerService,
	ent *entitlements.Service) {
	h := handlers.NewProjectHandler(projectRepo, database, encKey, metricRepo, oauthRepo, seoRepo, dataForSEOSvc, rapidAPISvc, crawler, ent)

	g.GET("/projects", h.List)
	g.POST("/projects", h.Create)
	g.POST("/onboard", h.Onboard)

	projectScoped := g.Group("/projects/:id")
	projectScoped.Use(middleware.ProjectGuard(projectRepo))
	{
		projectScoped.GET("", func(c *gin.Context) {
			userID := c.MustGet("user_id").(uint)
			id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
			p, _ := projectRepo.FindByIDAndUser(uint(id), userID)
			utils.Success(c, p, nil)
		})
		projectScoped.PATCH("", h.Update)
		projectScoped.DELETE("", h.Delete)
	}
}

func registerDashboardRoutes(g *gin.RouterGroup,
	projectRepo repository.ProjectRepository,
	metricRepo repository.MetricRepository,
	insightRepo repository.InsightRepository,
	seoRepo repository.SEORepository,
	taskRepo repository.TaskRepository) {

	h := handlers.NewDashboardHandler(projectRepo, metricRepo, insightRepo, seoRepo, taskRepo)

	g.GET("/dashboard/snapshot", h.Snapshot)
	g.GET("/dashboard/metrics", h.Metrics)
	g.GET("/dashboard/traffic", h.Traffic)
	g.GET("/dashboard/insights", h.Insights)
	g.GET("/dashboard/tasks", h.Tasks)
	g.POST("/dashboard/tasks", h.CreateTask)
	g.GET("/competitors", h.Competitors)
	g.GET("/alerts", h.Alerts)
}

func registerSEORoutes(
	g *gin.RouterGroup,
	projectRepo repository.ProjectRepository,
	seoRepo repository.SEORepository,
	oauthRepo repository.OAuthRepository,
	dataForSEOSvc services.DataForSEOService,
	crawler services.SEOCrawlerService,
	keywords services.KeywordService,
	encKey []byte,
	openai services.OpenAIService,
) {
	h := handlers.NewSEOHandler(projectRepo, seoRepo, oauthRepo, dataForSEOSvc, crawler, keywords, encKey)
	h.SetOpenAI(openai)

	g.POST("/seo/audit/run", h.AuditRun)
	g.GET("/seo/audit", h.GetAuditStatus)
	g.GET("/seo/issues", h.Issues)
	g.GET("/seo/keywords", h.Keywords)
	g.POST("/seo/keywords", h.KeywordsPost)
	g.GET("/seo/report", h.Report)
	g.PUT("/seo/issues/:id", h.ResolveIssue)
	g.GET("/seo/rank-tracking", h.RankTracking)
	g.GET("/seo/position-tracking", h.GetPositionTracking)
	g.POST("/seo/position-tracking", h.SavePositionTracking)
	g.POST("/seo/position-tracking/refresh", h.RefreshPositionTracking)
	g.GET("/seo/site-audit", h.ListSiteAudit)
	g.GET("/seo/site-audit/campaign", h.GetSiteAudit)
	g.POST("/seo/site-audit", h.SaveSiteAudit)
	g.POST("/seo/site-audit/run", h.RunSiteAudit)
	g.GET("/seo/backlinks", h.Backlinks)
	g.GET("/seo/referring-domains", h.ReferringDomains)
	g.GET("/seo/backlink-audit", h.BacklinkAudit)
	g.POST("/seo/backlink-audit", h.SaveBacklinkAuditCampaign)
	g.POST("/seo/backlink-audit/items", h.SaveBacklinkAuditItem)
	g.DELETE("/seo/backlink-audit/items/:id", h.DeleteBacklinkAuditItem)
	g.GET("/seo/backlink-audit/disavow.txt", h.BacklinkAuditDisavowTXT)
	g.GET("/seo/sensor", h.Sensor)
	g.GET("/seo/seoquake", h.SEOquake)
	g.GET("/seo/semrush-rank", h.SemrushRank)
	g.GET("/seo/domain-explorer", h.DomainExplorer)
	g.GET("/seo/domain-overview", h.DomainOverview)
	g.GET("/seo/organic-rankings", h.OrganicRankings)
	g.GET("/seo/top-pages", h.TopPages)
	g.GET("/seo/keyword-overview", h.KeywordOverview)
	g.GET("/seo/keyword-magic", h.KeywordMagic)
	g.GET("/seo/keyword-strategy", h.KeywordStrategy)
	g.GET("/seo/saved-keywords", h.SavedKeywords)
	g.GET("/seo/topic-research", h.TopicResearch)
	g.GET("/seo/content-template", h.ContentTemplate)
	g.POST("/seo/content-template", h.SaveContentTemplate)
	g.GET("/seo/seo-writing-assistant", h.SEOWritingAssistant)
	g.POST("/seo/seo-writing-assistant", h.SaveSWADocument)
	g.POST("/seo/seo-writing-assistant/ai", h.SWARewrite)
	g.GET("/seo/ai-visibility", h.AIVisibility)
	g.GET("/seo/prompt-research", h.PromptResearch)
	g.GET("/seo/brand-performance", h.BrandPerformance)
	g.GET("/seo/keyword-gap", h.KeywordGap)
	g.GET("/seo/domain-compare", h.DomainCompare)
	g.GET("/seo/content-gap", h.ContentGap)
	g.GET("/seo/citation-gap", h.CitationGap)
	g.GET("/seo/backlink-gap", h.BacklinkGap)
	g.GET("/seo/backlink-explorer", h.BacklinkExplorer)
	g.GET("/seo/ai-visibility-gap", h.AIVisibilityGap)

	g.GET("/content/dashboard", h.ContentDashboard)
	g.GET("/content/my-content", h.ContentMyContent)
	g.GET("/content/topic-finder", h.ContentTopicFinder)
	g.GET("/content/seo-brief", h.ContentSEOBrief)
	g.POST("/content/ai-article", h.ContentAIArticle)
	g.POST("/content/optimizer", h.ContentOptimizer)
	g.POST("/content/repurpose", h.ContentRepurpose)
}

func registerSocialRoutes(
	g *gin.RouterGroup,
	projectRepo repository.ProjectRepository,
	oauthRepo repository.OAuthRepository,
	metricRepo repository.MetricRepository,
	seoRepo repository.SEORepository,
	taskRepo repository.TaskRepository,
	toolkitRepo repository.SocialToolkitRepository,
	rapidAPISvc services.RapidAPIService,
	scraperService services.SocialScraperService,
	metaService services.MetaService,
	linkedinService services.LinkedinService,
	metaPageAccessToken string,
	linkedinAccessToken string,
	encKey []byte,
) {
	h := handlers.NewSocialHandler(projectRepo, metricRepo, oauthRepo, rapidAPISvc, scraperService, metaService, linkedinService, metaPageAccessToken, linkedinAccessToken, encKey)
	h.SetSEORepo(seoRepo)
	h.SetTaskRepo(taskRepo)
	h.SetToolkitRepo(toolkitRepo)

	g.GET("/social/insights", h.SocialInsights)
	g.GET("/social/ideas", h.SocialIdeas)
	g.POST("/social/insights/refresh", h.RefreshSocial)
	g.GET("/social/history", h.SocialHistory)
	g.GET("/social/profile", h.PublicProfile)
	g.GET("/social/related", h.RelatedProfiles)
	g.GET("/social/dashboard", h.SocialDashboard)
	g.GET("/social/poster", h.SocialPoster)
	g.POST("/social/poster", h.CreateSocialPoster)
	g.GET("/social/tracker", h.SocialTracker)
	g.POST("/social/tracker", h.AddSocialTracker)
	g.DELETE("/social/tracker/:id", h.DeleteSocialTracker)
	g.GET("/social/content-insights", h.SocialContentInsights)
	g.GET("/social/analytics", h.SocialAnalytics)
	g.GET("/social/influencer", h.SocialInfluencer)
	g.GET("/social/media-monitoring", h.SocialMediaMonitoring)
}

func registerContentRoutes(g *gin.RouterGroup, projectRepo repository.ProjectRepository, insightRepo repository.InsightRepository, openai services.OpenAIService, cfg *config.Config) {
	h := handlers.NewContentHandler(projectRepo, insightRepo, openai, cfg)

	g.POST("/content/generate", h.Generate)
}

func registerTaskRoutes(g *gin.RouterGroup, insightRepo repository.InsightRepository) {
	h := handlers.NewTaskHandler(insightRepo)

	g.PATCH("/tasks/:id/toggle", h.Toggle)
}

func registerSystemRoutes(g *gin.RouterGroup, projectRepo repository.ProjectRepository, taskRepo repository.TaskRepository, cfg *config.Config) {
	h := handlers.NewSystemHandler(taskRepo, projectRepo, cfg)

	g.GET("/system/automations", h.GetAutomations)
	g.POST("/system/automations", h.CreateAutomation)
	g.PATCH("/system/automations/:id/toggle", h.ToggleAutomation)

	g.GET("/system/calendar", h.GetCalendar)
	g.POST("/system/calendar/event", h.CreateCalendarEvent)
	g.PATCH("/system/calendar/event/:id", h.UpdateCalendarEvent)
	g.DELETE("/system/calendar/event/:id", h.DeleteCalendarEvent)
}

func registerSyncRoutes(
	g *gin.RouterGroup,
	projectRepo repository.ProjectRepository,
	metricRepo repository.MetricRepository,
	oauthRepo repository.OAuthRepository,
	seoRepo repository.SEORepository,
	gscService services.GSCService,
	metaService services.MetaService,
	linkedinService services.LinkedinService,
	keywordService services.KeywordService,
	crawler services.SEOCrawlerService,
	encKey []byte,
	metaPageToken string,
	linkedinToken string,
) {
	h := handlers.NewSyncHandler(projectRepo, metricRepo, oauthRepo, seoRepo, gscService, metaService, linkedinService, keywordService, crawler, encKey, metaPageToken, linkedinToken)
	g.POST("/projects/:id/sync", h.SyncProject)
}

func registerIntegrationRoutes(g *gin.RouterGroup, projectRepo repository.ProjectRepository, oauthRepo repository.OAuthRepository, googleConfig *oauth2.Config, metaConfig *oauth2.Config, linkedinConfig *oauth2.Config, encKey []byte, cfg *config.Config) {
	h := handlers.NewIntegrationHandler(projectRepo, oauthRepo, googleConfig, metaConfig, linkedinConfig, encKey, cfg)
	g.GET("/integrations", h.List)
	g.GET("/integrations/google/auth-url", h.GoogleAuthURL)
	g.GET("/integrations/google/callback", h.GoogleCallback)
	g.GET("/integrations/meta/auth-url", h.MetaAuthURL)
	g.GET("/integrations/meta/callback", h.MetaCallback)
	g.GET("/integrations/linkedin/auth-url", h.LinkedinAuthURL)
	g.GET("/integrations/linkedin/callback", h.LinkedinCallback)
	g.DELETE("/integrations/:provider", h.Disconnect)
}
