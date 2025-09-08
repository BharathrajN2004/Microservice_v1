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

	"scrapuncle/ent"
	pb "scrapuncle/generated/group/proto/group"
	"scrapuncle/services/group/grpc"
	"scrapuncle/services/group/handlers"
	"scrapuncle/services/group/repository"
	"scrapuncle/services/group/service"
	"scrapuncle/shared/config"
	"scrapuncle/shared/database"
	"scrapuncle/shared/middleware"
)

// GroupModule provides Group service specific dependencies
var GroupModule = fx.Options(
	fx.Provide(
		NewEntClient,
		repository.NewGroupRepository,
		service.NewGroupService,
		handlers.NewGroupHandler,
		grpc.NewGroupGRPCServer,
		NewFiberApp,
		NewGRPCServer,
	),
	fx.Invoke(
		SetupRoutes,
		StartHTTPServer,
		StartGRPCServer,
	),
)

// NewEntClient extracts the ent.Client from the database.Database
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
func NewGRPCServer() *grpcServer.Server {
	return grpcServer.NewServer()
}

// SetupRoutes configures HTTP routes
func SetupRoutes(app *fiber.App, groupHandler *handlers.GroupHandler, authMiddleware *middleware.AuthMiddleware) {
	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "group"})
	})

	// Group API routes
	api := app.Group("/api/v1")
	groups := api.Group("/groups", authMiddleware.ValidateJWT())

	// Group management
	groups.Post("/", groupHandler.CreateGroup)
	groups.Get("/:id", groupHandler.GetGroup)
	groups.Get("/", groupHandler.GetUserGroups)
	groups.Put("/:id", groupHandler.UpdateGroup)
	groups.Delete("/:id", groupHandler.DeleteGroup)

	// Member management
	groups.Post("/:id/members", groupHandler.AddMember)
	groups.Get("/:id/members", groupHandler.GetGroupMembers)
	groups.Put("/:id/members/:userId/role", groupHandler.UpdateMemberRole)
	groups.Delete("/:id/members/:userId", groupHandler.RemoveMember)

	// Group actions
	groups.Post("/invitations/:invitationId/accept", groupHandler.AcceptInvitation)
	groups.Post("/:id/leave", groupHandler.LeaveGroup)
	groups.Get("/:id/members/:userId/role", groupHandler.GetMemberRole)
	groups.Get("/:id/permissions/:permission", groupHandler.CheckPermission)
}

// StartHTTPServer starts the HTTP server
func StartHTTPServer(lc fx.Lifecycle, app *fiber.App, cfg *config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				port := cfg.HTTP.GroupPort
				if port == "" {
					port = "8082" // Default port for Group service
				}
				// Remove leading colon if present
				if port[0] == ':' {
					port = port[1:]
				}
				logrus.Infof("Group HTTP server starting on port %s", port)
				if err := app.Listen(":" + port); err != nil {
					logrus.Fatalf("Failed to start HTTP server: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logrus.Info("Group HTTP server shutting down")
			return app.Shutdown()
		},
	})
}

// StartGRPCServer starts the gRPC server
func StartGRPCServer(lc fx.Lifecycle, server *grpcServer.Server, groupGRPCServer *grpc.GroupGRPCServer, cfg *config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Register the Group service
			pb.RegisterGroupServiceServer(server, groupGRPCServer)

			go func() {
				grpcPort := "9082" // Default gRPC port for Group service
				if cfg.GRPC.GroupPort != "" {
					grpcPort = cfg.GRPC.GroupPort
				}

				lis, err := net.Listen("tcp", ":"+grpcPort)
				if err != nil {
					logrus.Fatalf("Failed to listen on gRPC port %s: %v", grpcPort, err)
				}

				logrus.Infof("Group gRPC server starting on port %s", grpcPort)
				if err := server.Serve(lis); err != nil {
					logrus.Fatalf("Failed to start gRPC server: %v", err)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			logrus.Info("Group gRPC server shutting down")
			server.GracefulStop()
			return nil
		},
	})
}