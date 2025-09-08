package fx

import (
	"scrapuncle/shared/config"
	"scrapuncle/shared/database"
	"scrapuncle/shared/messaging"
	"scrapuncle/shared/middleware"

	"go.uber.org/fx"
)

// SharedModule provides common dependencies used across all services
var SharedModule = fx.Options(
	fx.Provide(
		config.Load,
		database.NewDatabase,
		messaging.NewNATSClient,
		middleware.NewAuthMiddleware,
	),
)

// HTTPModule and GRPCModule are now defined in service-specific modules
// These are kept here for reference but not used directly