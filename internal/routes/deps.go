package routes

import (
	"os"
	"zurl/config"
	"zurl/config/db"
	"zurl/internal/features/auth"
	"zurl/internal/features/link"
	"zurl/internal/features/user"
	"zurl/internal/shared/middleware"
	"zurl/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

const (
	AppCotizaERP uint64 = 1
	AppTask      uint64 = 2
	AppAdmin     uint64 = 3
)

var (
	maker  *utils.PasetoMaker
	authUc auth.Service
	userUc user.Service
	linkUc link.Service
)

func Init() {
	rd := config.Rdb
	maker = utils.NewPasetoMaker()

	frontendURL := os.Getenv("HOST_URL_PROD")
	if frontendURL == "" {
		frontendURL = "http://localhost:5173"
	}

	aRp := auth.NewSqliteRepository(db.DB)
	authUc = auth.NewUseCase(aRp, rd, maker, frontendURL)

	uRp := user.NewSqliteRepository(db.DB)
	userUc = user.NewUseCase(uRp, authUc)

	lRp := link.NewSqliteRepository(db.DB)
	linkUc = link.NewUseCase(lRp, userUc, rd)

}

func authMiddleware() gin.HandlerFunc {
	return middleware.AuthMiddleware(maker, config.Rdb)
}

func preAuthMiddleware() gin.HandlerFunc {
	return middleware.PreAuthMiddleware(config.Rdb)
}

func idempotencyMiddleware() gin.HandlerFunc {
	return middleware.IdempotencyMiddleware(config.Rdb)
}
