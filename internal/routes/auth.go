package routes

import (
	"time"
	"zurl/internal/features/auth"
	"zurl/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func AuthRoutes(rg *gin.RouterGroup) {
	s := authUc
	h := auth.NewAuthHandler(s)

	sensitiveLimiter := middleware.RateLimiterMiddleware(rate.Every(time.Minute/5), 5)

	public := rg.Group("")
	public.Use(idempotencyMiddleware())
	{
		public.POST("/login", sensitiveLimiter, h.Login)
		public.POST("/forward-email-verification", sensitiveLimiter, h.ForwardEmailVerification)
		public.POST("/forgot-password", sensitiveLimiter, h.SendPasswordReset)
		public.POST("/register", sensitiveLimiter, h.Register)
		public.POST("/logout", h.Logout)
		public.POST("/refresh-token", h.RefreshToken)
	}

	protected := rg.Group("/")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.GET("/confirm-account", h.ConfirmAccount)
		protected.GET("/session", h.GetSession)
		protected.POST("/verify-email", h.VerifyEmail)
		protected.PATCH("/reset-password", h.ResetPassword)
		protected.PATCH("/change-password", h.UpdatePassword)
	}
}
