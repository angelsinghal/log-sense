package api

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/auth"
	"github.com/angelsinghal/logsense/internal/metrics"
	"github.com/angelsinghal/logsense/internal/middleware"
)

type RouterConfig struct {
	Handler              *Handler
	AuthHandler          *AuthHandler
	UsersHandler         *UsersHandler
	AlertRulesHandler    *AlertRulesHandler
	OnCallHandler        *OnCallHandler
	ObservabilityHandler *ObservabilityHandler
	JWT                  *auth.JWTManager
	CookieCfg            auth.CookieConfig
	RateLimitRPS         float64
	RateLimitBurst       int
	Logger               *slog.Logger
}

func NewRouter(cfg RouterConfig) *gin.Engine {
	router := gin.New()
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	router.Use(
		gin.Recovery(),
		middleware.RequestID(),
		middleware.StructuredLogger(logger),
		middleware.CORS(),
	)
	if cfg.RateLimitRPS > 0 {
		router.Use(middleware.NewRateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst).Middleware())
	}

	router.GET("/health", cfg.Handler.Health)
	router.GET("/health/live", cfg.Handler.Liveness)
	router.GET("/health/ready", cfg.Handler.Readiness)
	router.GET("/metrics", gin.WrapH(metrics.Handler()))

	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register-admin", cfg.AuthHandler.RegisterAdmin)
		authRoutes.POST("/login", cfg.AuthHandler.Login)
		authRoutes.POST("/logout", cfg.AuthHandler.Logout)

		authRoutes.GET("/me",
			middleware.Authenticate(cfg.JWT, cfg.CookieCfg),
			cfg.AuthHandler.Me,
		)
	}

	authenticate := middleware.Authenticate(cfg.JWT, cfg.CookieCfg)

	v1 := router.Group("/api/v1")
	v1.Use(authenticate)
	{
		v1.POST("/ingest", cfg.Handler.Ingest)
		v1.GET("/logs/search", cfg.Handler.SearchLogs)
		v1.GET("/logs/analytics", cfg.Handler.LogAnalytics)
		v1.GET("/incidents", cfg.Handler.ListIncidents)
		v1.GET("/incidents/:id", cfg.Handler.GetIncident)
		v1.GET("/metrics", cfg.Handler.GetMetrics)
		v1.GET("/observability/dashboard", cfg.ObservabilityHandler.Dashboard)

		v1.GET("/alert-rules", cfg.AlertRulesHandler.List)
		v1.GET("/alert-rules/:id", cfg.AlertRulesHandler.Get)
		v1.POST("/alert-rules",
			middleware.RequireAdmin(),
			cfg.AlertRulesHandler.Create,
		)
		v1.PUT("/alert-rules/:id",
			middleware.RequireAdmin(),
			cfg.AlertRulesHandler.Update,
		)
		v1.DELETE("/alert-rules/:id",
			middleware.RequireAdmin(),
			cfg.AlertRulesHandler.Delete,
		)
		v1.GET("/oncall-schedules", cfg.OnCallHandler.ListSchedules)
		v1.POST("/oncall-schedules",
			middleware.RequireAdmin(),
			cfg.OnCallHandler.CreateSchedule,
		)

		v1.POST("/incidents/:id/resolve",
			middleware.RequireAdmin(),
			cfg.Handler.ResolveIncident,
		)
	}

	users := router.Group("/users")
	users.Use(authenticate, middleware.RequireAdmin())
	{
		users.GET("", cfg.UsersHandler.ListUsers)
		users.POST("", cfg.UsersHandler.CreateUser)
	}

	return router
}
