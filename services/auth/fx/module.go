package fx

import (
	"context"
	"net"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/sirupsen/logrus"
	"go.uber.org/fx"
	grpcServer "google.golang.org/grpc"

	pb "scrapuncle/generated/auth/proto/auth"
	"scrapuncle/services/auth/grpc"
	"scrapuncle/services/auth/handlers"
	"scrapuncle/services/auth/repository"
	"scrapuncle/services/auth/service"
	"scrapuncle/shared/config"
	"scrapuncle/shared/middleware"
)

// AuthModule provides Auth service specific dependencies
var AuthModule = fx.Options(
	fx.Provide(
		repository.NewUserRepository,
		service.NewAuthService,
		handlers.NewAuthHandler,
		grpc.NewAuthGRPCServer,
		NewFiberApp,
		NewGRPCServer,
	),
	fx.Invoke(
		SetupRoutes,
		StartHTTPServer,
		StartGRPCServer,
	),
)

// NewFiberApp creates a new Fiber application with middleware
func NewFiberApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			logrus.Error(err)
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "*",
	}))

	return app
}

// NewGRPCServer creates a new gRPC server
func NewGRPCServer() *grpcServer.Server {
	return grpcServer.NewServer()
}

// SetupRoutes configures HTTP routes
func SetupRoutes(app *fiber.App, authHandler *handlers.AuthHandler, authMiddleware *middleware.AuthMiddleware) {
	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "auth"})
	})

	// Auth routes
	api := app.Group("/api/v1")
	auth := api.Group("/auth")

	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/profile", authMiddleware.ValidateJWT(), authHandler.GetProfile)
	auth.Put("/profile", authMiddleware.ValidateJWT(), authHandler.UpdateProfile)
	auth.Put("/change-password", authMiddleware.ValidateJWT(), authHandler.ChangePassword)

	// Friend management routes
	api.Get("/friends", authMiddleware.ValidateJWT(), authHandler.GetFriends)
	api.Post("/friends/request", authMiddleware.ValidateJWT(), authHandler.SendFriendRequest)
	api.Put("/friends/accept", authMiddleware.ValidateJWT(), authHandler.AcceptFriendRequest)
	api.Delete("/friends/remove", authMiddleware.ValidateJWT(), authHandler.RemoveFriend)
}

// StartHTTPServer starts the HTTP server
func StartHTTPServer(lc fx.Lifecycle, app *fiber.App, cfg *config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				logrus.Infof("Auth HTTP server starting on port %s", cfg.HTTP.AuthPort)
				if err := app.Listen(":" + cfg.HTTP.AuthPort); err != nil {
					logrus.Fatalf("Failed to start HTTP server: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logrus.Info("Auth HTTP server shutting down")
			return app.Shutdown()
		},
	})
}

// StartGRPCServer starts the gRPC server
func StartGRPCServer(lc fx.Lifecycle, server *grpcServer.Server, authGRPCServer *grpc.AuthGRPCServer, cfg *config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Register the Auth service
			pb.RegisterAuthServiceServer(server, authGRPCServer)

			go func() {
				grpcPort := "9080" // Default gRPC port for Auth service
				if cfg.GRPC.AuthPort != "" {
					grpcPort = cfg.GRPC.AuthPort
				}

				lis, err := net.Listen("tcp", ":"+grpcPort)
				if err != nil {
					logrus.Fatalf("Failed to listen on gRPC port %s: %v", grpcPort, err)
				}

				logrus.Infof("Auth gRPC server starting on port %s", grpcPort)
				if err := server.Serve(lis); err != nil {
					logrus.Fatalf("Failed to start gRPC server: %v", err)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			logrus.Info("Auth gRPC server shutting down")
			server.GracefulStop()
			return nil
		},
	})
}
