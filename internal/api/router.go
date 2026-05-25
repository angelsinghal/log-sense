package api

import (
	"github.com/gin-gonic/gin"
)

func NewRouter(handler *Handler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())

	router.GET("/health", handler.Health)

	v1 := router.Group("/api/v1")
	{
		v1.POST("/ingest", handler.Ingest)
		v1.GET("/incidents", handler.ListIncidents)
		v1.GET("/incidents/:id", handler.GetIncident)
		v1.POST("/incidents/:id/resolve", handler.ResolveIncident)
		v1.GET("/metrics", handler.GetMetrics)
	}

	return router
}
