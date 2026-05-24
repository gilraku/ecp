package submission

import (
	"github.com/gin-gonic/gin"
	"github.com/gilraku/ecp/api/internal/auth"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authSvc *auth.Service) {
	g := rg.Group("/submissions")
	g.Use(authSvc.Middleware())
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:id", h.Get)
	g.POST("/:id/submit", h.Submit)
	g.POST("/:id/approve", h.Approve)
	g.POST("/:id/request-revision", h.RequestRevision)
	g.POST("/:id/reject", h.Reject)
}
