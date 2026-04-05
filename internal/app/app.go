package app

import (
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/infrastructure/config"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/infrastructure/mongo"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/jwt"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/middleware"

	"fmt"
	"log"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	locationhandler "github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/handler"
	locationrepo "github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/repository"
	locationusecase "github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/usecase"
	authhandler "github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth/handler"
	authusecase "github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth/usecase"
	userhandler "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/handler"
	userrepo "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/repository"
	userusecase "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/usecase"
)

func init() {
	_ = godotenv.Load()
}

// App represents the main application containing the Echo instance.
type App struct {
	echo *echo.Echo
}

// NewApp initializes the application components and returns a new App instance.
func NewApp(cfg *config.Config) (*App, error) {
	e := echo.New()

	// MongoDB setup
	mongoClient, err := mongo.NewRegistry(cfg.MongoURI, cfg.DBName)
	if err != nil {
		return nil, err
	}
	db := mongoClient.Client.Database

	// Services
	jwtService := jwt.NewJWTService(cfg.JWTSecret, cfg.JWTExpireTime)

	// User module
	userRepo := userrepo.NewUserRepository(db)
	userTokenRepo := userrepo.NewUserTokenRepository(db)
	userUsecase := userusecase.NewUsecase(userRepo, userTokenRepo, jwtService)

	// Auth module
	authUsecase := authusecase.NewAuthUsecase(userRepo, userTokenRepo, jwtService)

	// Middleware
	setupMiddleware(e, cfg, jwtService, userTokenRepo)

	// API routes
	api := e.Group("/api")

	userHandler := userhandler.NewHandler(userUsecase)
	userhandler.RegisterUserRoutes(api, userHandler)

	authHandler := authhandler.NewHandler(authUsecase)
	authhandler.RegisterAuthRoutes(api, authHandler)

	// Location module
	locationRepo := locationrepo.NewLocationRepository(db)
	locationUsecase := locationusecase.NewUsecase(locationRepo)
	locationHandler := locationhandler.NewHandler(locationUsecase)
	locationhandler.RegisterLocationRoutes(api, locationHandler)

	// Serve static docs
	e.Static("/docs", "docs")

	fmt.Println("\nRegistered Routes:")
	for _, route := range e.Routes() {
		fmt.Printf("%-7s %s\n", route.Method, route.Path)
	}
	fmt.Println()

	e.Logger.Info("Starting Spatial Data Platform Backend...")
	return &App{echo: e}, nil
}

// setupMiddleware configures middleware, including JWT auth
func setupMiddleware(e *echo.Echo, cfg *config.Config, jwtService jwt.JWTService, tokenRepo userrepo.UserTokenRepository) {
	corsMiddleware := middleware.NewCORSMiddleware(cfg.AllowOrigins)

	e.Use(corsMiddleware.MiddlewareFunc())

	e.Use(echoMiddleware.RequestLoggerWithConfig(echoMiddleware.RequestLoggerConfig{
		LogStatus: true,
		LogURI:    true,
		LogMethod: true,
		LogError:  true,
		LogValuesFunc: func(c echo.Context, v echoMiddleware.RequestLoggerValues) error {
			if v.Error != nil {
				log.Printf("[API ERROR] method=%s, uri=%s, status=%d, err=%v", v.Method, v.URI, v.Status, v.Error)
			} else {
				log.Printf("[API] method=%s, uri=%s, status=%d", v.Method, v.URI, v.Status)
			}
			return nil
		},
	}))
	e.Use(echoMiddleware.Recover())

	skipRoutes := []middleware.SkipRoute{
		{Method: "POST", Path: "/api/auth/login"},
		{Method: "POST", Path: "/api/auth/reset-password"},
		{Method: "POST", Path: "/api/users/register"},
		{Method: "POST", Path: "/api/users"},
		{Method: "GET", Path: "/docs/*"},
	}

	authMiddleware := middleware.NewJWTAuthMiddleware(jwtService, tokenRepo, skipRoutes)

	e.Use(authMiddleware.MiddlewareFunc())
}

// Start runs the Echo server on the specified address.
func (a *App) Start(addr string) error {
	return a.echo.Start(addr)
}
