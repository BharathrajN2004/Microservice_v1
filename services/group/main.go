package main

import (
	"go.uber.org/fx"

	sharedFx "scrapuncle/shared/fx"
	groupFx "scrapuncle/services/group/fx"
)

func main() {
	fx.New(
		sharedFx.SharedModule,
		groupFx.GroupModule,
	).Run()
}