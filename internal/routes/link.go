package routes

import (
	"zurl/internal/features/link"

	"github.com/gin-gonic/gin"
)

func LinkRoutes(rg *gin.RouterGroup) {
	h := link.NewHandler(linkUc)

	protected := rg.Group("/links")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.GET("", h.GetAll)
		protected.POST("", h.Create)
		protected.GET("/:id", h.GetByID)
		protected.PUT("/:id", h.Update)
	}
}

func LinkPublicRoutes(r *gin.Engine) {
	h := link.NewHandler(linkUc)
	r.GET("/:shortURL", h.Redirect)
}
