package main

import (
	"github.com/amarnathcjd/gogram/telegram"

	"main/api"
)

func startAPIServer(bot *telegram.Client) {
	api.StartAPIServer(bot)
}
