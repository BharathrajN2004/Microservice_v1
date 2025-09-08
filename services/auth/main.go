package main

import (
	"go.uber.org/fx"

	sharedFx "scrapuncle/shared/fx"
	authFx "scrapuncle/services/auth/fx"
)

func main() {
	fx.New(
		sharedFx.SharedModule,
		authFx.AuthModule,
	).Run()
}