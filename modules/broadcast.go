package modules

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/database"
)

func BroadcastFunc(m *telegram.NewMessage) error {
	if !slices.Contains(config.OwnerId, m.SenderID()) {
		m.Respond("You are not authorised to use this command.")
		return telegram.EndGroup
	}

	// 1. Identify the message to broadcast
	var isReply bool
	var replyMsg *telegram.NewMessage
	var err error

	if m.IsReply() {
		replyMsg, err = m.GetReplyMessage()
		if err != nil {
			m.Respond("❌ Failed to fetch the reply message.")
			return telegram.EndGroup
		}
		isReply = true
	}

	broadcastText := m.Args()
	if !isReply && broadcastText == "" {
		m.Respond("❌ Please reply to a message or provide text after the command to broadcast.\n\n<b>Usage:</b>\n• Reply to a message with <code>/gcast</code>\n• Use <code>/gcast [text]</code>")
		return telegram.EndGroup
	}

	// 2. Fetch served users and chats
	users, err := database.GetServedUsers()
	if err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to fetch served users: %v", err))
		return telegram.EndGroup
	}

	chats, err := database.GetServedChats()
	if err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to fetch served chats: %v", err))
		return telegram.EndGroup
	}

	statusMsg, err := m.Respond(fmt.Sprintf("⚡ <b>Starting Broadcast...</b>\n\n👤 Target Users: <code>%d</code>\n💬 Target Chats: <code>%d</code>", len(users), len(chats)))
	if err != nil {
		statusMsg = m // fallback if Respond fails
	}

	go func() {
		successUsers := 0
		failedUsers := 0
		successChats := 0
		failedChats := 0

		// Broadcast to Users
		for _, userID := range users {
			var sendErr error
			if isReply {
				_, sendErr = replyMsg.ForwardTo(userID)
			} else {
				_, sendErr = m.Client.SendMessage(userID, broadcastText)
			}

			if sendErr != nil {
				failedUsers++
				log.Printf("Broadcast failed for user %d: %v", userID, sendErr)
				errStr := strings.ToLower(sendErr.Error())
				if strings.Contains(errStr, "blocked") || strings.Contains(errStr, "deactivated") || strings.Contains(errStr, "not found") || strings.Contains(errStr, "invalid") {
					database.DeleteServedUser(userID)
				}
			} else {
				successUsers++
			}
			time.Sleep(50 * time.Millisecond)
		}

		// Broadcast to Chats
		for _, chatID := range chats {
			var sendErr error
			if isReply {
				_, sendErr = replyMsg.ForwardTo(chatID)
			} else {
				_, sendErr = m.Client.SendMessage(chatID, broadcastText)
			}

			if sendErr != nil {
				failedChats++
				log.Printf("Broadcast failed for chat %d: %v", chatID, sendErr)
				errStr := strings.ToLower(sendErr.Error())
				if strings.Contains(errStr, "kicked") || strings.Contains(errStr, "forbidden") || strings.Contains(errStr, "not found") || strings.Contains(errStr, "invalid") {
					database.DeleteServedChat(chatID)
				}
			} else {
				successChats++
			}
			time.Sleep(50 * time.Millisecond)
		}

		// Update status message
		finalText := fmt.Sprintf(
			"📢 <b>Broadcast Completed!</b>\n\n"+
				"👤 <b>Users:</b>\n"+
				"• Success: <code>%d</code>\n"+
				"• Failed: <code>%d</code>\n"+
				"• Total: <code>%d</code>\n\n"+
				"💬 <b>Chats:</b>\n"+
				"• Success: <code>%d</code>\n"+
				"• Failed: <code>%d</code>\n"+
				"• Total: <code>%d</code>",
			successUsers, failedUsers, len(users),
			successChats, failedChats, len(chats),
		)
		if statusMsg != nil {
			statusMsg.Edit(finalText)
		} else {
			m.Respond(finalText)
		}
	}()

	return telegram.EndGroup
}
