package main

import (
	"go.uber.org/fx"

	sharedFx "scrapuncle/shared/fx"
	chatFx "scrapuncle/services/chat/fx"
)

func main() {
	fx.New(
		sharedFx.SharedModule,
		chatFx.ChatModule,
	).Run()
}