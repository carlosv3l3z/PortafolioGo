package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/swagger"
	"time"

	"portfolio-go/internal/handlers"
	"portfolio-go/internal/middleware"
)

type Params struct {
	App            *fiber.App
	AuthHandler    *handlers.AuthHandler
	UserHandler    *handlers.UserHandler
	ProjectHandler *handlers.ProjectHandler
	JWTSecret      string
	CORSOrigins    string
	UploadPath     string
}

func Setup(p Params) {
	p.App.Use(middleware.SetupCORS(p.CORSOrigins))

	p.App.Get("/swagger/*", swagger.HandlerDefault)

	p.App.Static("/uploads", p.UploadPath)

	api := p.App.Group("/api/v1")

	authRateLimiter := limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
	})

	auth := api.Group("/auth")
	auth.Post("/login", authRateLimiter, p.AuthHandler.Login)
	auth.Post("/register", authRateLimiter, p.AuthHandler.Register)

	protected := api.Group("", middleware.JWTProtected(p.JWTSecret))

	users := protected.Group("/users")
	users.Get("/", p.UserHandler.GetAll)
	users.Get("/:id", p.UserHandler.GetByID)
	users.Put("/:id", p.UserHandler.Update)
	users.Delete("/:id", p.UserHandler.Delete)

	projects := api.Group("/projects")
	projects.Get("/", p.ProjectHandler.GetAll)
	projects.Get("/:id", p.ProjectHandler.GetByID)
	projects.Post("/", middleware.JWTProtected(p.JWTSecret), p.ProjectHandler.Create)
	projects.Put("/:id", middleware.JWTProtected(p.JWTSecret), p.ProjectHandler.Update)
	projects.Delete("/:id", middleware.JWTProtected(p.JWTSecret), p.ProjectHandler.Delete)
}
