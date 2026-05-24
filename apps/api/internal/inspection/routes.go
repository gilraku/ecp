package inspection

import (
	"github.com/gin-gonic/gin"
	"github.com/gilraku/ecp/api/internal/auth"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authSvc *auth.Service) {
	g := rg.Group("/inspections")
	g.Use(authSvc.Middleware())
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:id", h.Get)
	g.PATCH("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.GET("/:id/sampling-results", h.ListSamplingResults)
	g.POST("/:id/sampling-results", h.AddSamplingResult)
	g.DELETE("/:id/sampling-results/:result_id", h.RemoveSamplingResult)
}
