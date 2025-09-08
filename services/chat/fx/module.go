package fx

import (
	"context"
	"net"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/websocket/v2"
	"github.com/sirupsen/logrus"
	"go.uber.org/fx"
	grpcServer "google.golang.org/grpc"

	"scrapuncle/ent"
	pb "scrapuncle/generated/chat/proto/chat"
	"scrapuncle/services/chat/grpc"
	"scrapuncle/services/chat/handlers"
	"scrapuncle/services/chat/repository"
	"scrapuncle/services/chat/service"
	groupRepo "scrapuncle/services/group/repository"
	"scrapuncle/shared/config"
	"scrapuncle/shared/database"
	"scrapuncle/shared/middleware"
)

// ChatModule provides Chat service specific dependencies
var ChatModule = fx.Options(
	fx.Provide(
		NewEntClient,
		repository.NewMessageRepository,
		groupRepo.NewGroupRepository,
		service.NewChatService,
		handlers.NewChatHandler,
		grpc.NewChatGRPCServer,
		NewFiberApp,
		NewGRPCServer,
	),
	fx.Invoke(
		SetupRoutes,
		StartHTTPServer,
		StartGRPCServer,
	),
)

// NewEntClient extracts the ent.Client from the Database struct
func NewEntClient(db *database.Database) *ent.Client {
	return db.Client
}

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
func NewGRPCServer(chatGRPCServer *grpc.ChatGRPCServer) *grpcServer.Server {
	server := grpcServer.NewServer()
	pb.RegisterChatServiceServer(server, chatGRPCServer)
	return server
}

// SetupRoutes configures HTTP routes
func SetupRoutes(app *fiber.App, chatHandler *handlers.ChatHandler, authMiddleware *middleware.AuthMiddleware) {
	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "chat"})
	})

	// WebSocket upgrade middleware
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	// WebSocket endpoint
	app.Get("/ws", websocket.New(chatHandler.WebSocketHandler))

	// Chat API routes
	api := app.Group("/api/v1", authMiddleware.ValidateJWT())
	chat := api.Group("/chat")

	chat.Post("/send", chatHandler.SendMessage)
	chat.Get("/direct/:recipientId", chatHandler.GetDirectMessages)
	chat.Get("/group/:groupId", chatHandler.GetGroupMessages)
	chat.Put("/messages/read", chatHandler.MarkAsRead)
	chat.Delete("/messages/:messageId", chatHandler.DeleteMessage)
	chat.Get("/unread-count", chatHandler.GetUnreadCount)
}

// StartHTTPServer starts the HTTP server
func StartHTTPServer(lc fx.Lifecycle, app *fiber.App, cfg *config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				port := cfg.HTTP.ChatPort
				if port == "" {
					port = "8081" // Default port for Chat service
				}
				// Remove leading colon if present
				if port[0] == ':' {
					port = port[1:]
				}
				logrus.Infof("Chat HTTP server starting on port %s", port)
				if err := app.Listen(":" + port); err != nil {
					logrus.Fatalf("Failed to start HTTP server: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logrus.Info("Chat HTTP server shutting down")
			return app.Shutdown()
		},
	})
}

// StartGRPCServer starts the gRPC server
func StartGRPCServer(lc fx.Lifecycle, server *grpcServer.Server, cfg *config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				grpcPort := "9081" // Default gRPC port for Chat service
				if cfg.GRPC.ChatPort != "" {
					grpcPort = cfg.GRPC.ChatPort
				}

				lis, err := net.Listen("tcp", ":"+grpcPort)
				if err != nil {
					logrus.Fatalf("Failed to listen on gRPC port %s: %v", grpcPort, err)
				}

				logrus.Infof("Chat gRPC server starting on port %s", grpcPort)
				if err := server.Serve(lis); err != nil {
					logrus.Fatalf("Failed to start gRPC server: %v", err)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			logrus.Info("Chat gRPC server shutting down")
			server.GracefulStop()
			return nil
		},
	})
}