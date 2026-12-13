package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/database"
	"main/modules"
)

func newBotClient(dc int) (*telegram.Client, error) {
	return telegram.NewClient(telegram.ClientConfig{
		AppID:         config.ApiId,
		AppHash:       config.ApiHash,
		LogLevel:      telegram.LogError,
		ParseMode:     "HTML",
		MemorySession: true,
		DataCenter:    dc,
	})
}

func main() {
	defer database.Disconnect()

	if err := database.MigrateUsers(); err != nil {
		log.Panicf("MigrateUsers Error: %v", err)
	}
	if err := database.MigrateChats(); err != nil {
		log.Panicf("MigrateChats Error: %v", err)
	}

	client, err := newBotClient(0)
	if err != nil {
		log.Panic(err)
	}

	if err := client.LoginBot(config.Token); err != nil {
		if strings.Contains(err.Error(), "ACCESS_TOKEN_EXPIRED") {
			fmt.Println("❌ Bot token has been revoked or expired.")
			os.Exit(1)
		}
		if re := regexp.MustCompile(`associated with DC (\d+)`); re.MatchString(err.Error()) {
			dc, _ := strconv.Atoi(re.FindStringSubmatch(err.Error())[1])
			client, err = newBotClient(dc)
			if err != nil {
				log.Panic(err)
			}
			if err := client.LoginBot(config.Token); err != nil {
				log.Panic(err)
			}
		} else {
			log.Panic(err)
		}
	}

	modules.BotInfo, err = client.GetMe()
	if err != nil {
		client.SendMessage(config.LoggerId, "Failed to getMe: "+err.Error())
	}

	modules.LoadMods(client)

	startAPIServer(client)
	client.SendMessage(config.LoggerId, "Started...")
	log.Println("✅ Bot Started")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	idleDone := make(chan struct{})
	go func() {
		client.Idle()
		close(idleDone)
	}()

	select {
	case sig := <-sigCh:
		log.Printf("🛑 Received signal %v, shutting down gracefully...", sig)
	case <-idleDone:
		log.Println("🛑 Client idle loop exited, shutting down...")
	}
}
