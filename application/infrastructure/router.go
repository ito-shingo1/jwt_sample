package infrastructure

import (
	"context"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	inf "jwt_sample/application/interfaces"
	"jwt_sample/application/usecases"
)

// WARNING: 本番環境では環境変数から秘密鍵を取得すること
const jwtSecret = "super-secret-key-change-in-production"

func SetupRoutes(e *echo.Echo) {
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	db, err := NewDB()
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := SeedUsers(context.Background(), db); err != nil {
		log.Fatalf("failed to seed users: %v", err)
	}

	userRepo := inf.NewUserRepository(db)
	authInteractor := &usecases.AuthInteractor{
		UserRepository: userRepo,
		JWTSecret:      jwtSecret,
	}
	authController := &inf.AuthController{
		AuthInteractor: *authInteractor,
	}

	auth := e.Group("/auth")
	auth.POST("/register", authController.Register())
	auth.POST("/login", authController.Login())

	protected := e.Group("/auth")
	protected.Use(CreateJWTMiddleware(authInteractor))
	protected.GET("/me", authController.Me())
}
