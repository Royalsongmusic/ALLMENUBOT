package modules

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/database"
)

// BroadcastFunc supports: /broadcast -user -assistant -pin <text>
// -user targets private users; -assistant targets chats/groups; -pin pins
// successfully delivered messages in chats where the bot has pin permission.
func BroadcastFunc(m *telegram.NewMessage) error {
	allowed := false
	for _, ownerID := range config.OwnerId {
		if ownerID == m.SenderID() {
			allowed = true
			break
		}
	}
	if !allowed {
		m.Respond("You are not authorised to use this command.")
		return telegram.EndGroup
	}

	args := strings.Fields(m.Args())
	targetUsers, targetChats, pin := false, false, false
	textArgs := make([]string, 0, len(args))
	for _, arg := range args {
		switch strings.ToLower(arg) {
		case "-user":
			targetUsers = true
		case "-assistant":
			targetChats = true
		case "-pin":
			pin = true
		default:
			textArgs = append(textArgs, arg)
		}
	}
	// If no target selector is given, preserve the previous all-targets behavior.
	if !targetUsers && !targetChats {
		targetUsers, targetChats = true, true
	}

	isReply := m.IsReply()
	var replyMsg *telegram.NewMessage
	var err error
	if isReply {
		replyMsg, err = m.GetReplyMessage()
		if err != nil {
			m.Respond("❌ Failed to fetch the replied message.")
			return telegram.EndGroup
		}
	}
	broadcastText := strings.TrimSpace(strings.Join(textArgs, " "))
	if !isReply && broadcastText == "" {
		m.Respond("❌ Reply to a message or provide text.\n\n<b>Usage:</b>\n<code>/broadcast -user -assistant -pin TESTING BROADCAST</code>\n\n<code>-user</code>: private users\n<code>-assistant</code>: groups/chats\n<code>-pin</code>: pin delivered messages in groups")
		return telegram.EndGroup
	}

	var users, chats []int64
	if targetUsers {
		users, err = database.GetServedUsers()
		if err != nil {
			m.Respond(fmt.Sprintf("❌ Failed to fetch users: %v", err))
			return telegram.EndGroup
		}
	}
	if targetChats {
		chats, err = database.GetServedChats()
		if err != nil {
			m.Respond(fmt.Sprintf("❌ Failed to fetch chats: %v", err))
			return telegram.EndGroup
		}
	}
	statusMsg, err := m.Respond(fmt.Sprintf("📢 <b>Broadcast started</b>\n👤 Users: <code>%d</code>\n💬 Groups/chats: <code>%d</code>\n📌 Pin: <code>%t</code>", len(users), len(chats), pin))
	if err != nil {
		statusMsg = nil
	}

	go func() {
		successUsers, failedUsers, successChats, failedChats, pinned, pinFailed := 0, 0, 0, 0, 0, 0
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
				upper := strings.ToUpper(sendErr.Error())
				if strings.Contains(upper, "USER_DEACTIVATED") || strings.Contains(upper, "PEER_ID_INVALID") || strings.Contains(upper, "CHAT_WRITE_FORBIDDEN") {
					_ = database.DeleteServedUser(userID)
				}
			} else {
				successUsers++
			}
			time.Sleep(50 * time.Millisecond)
		}
		for _, chatID := range chats {
			var sendErr error
			var sent *telegram.NewMessage
			if isReply {
				sent, sendErr = replyMsg.ForwardTo(chatID)
			} else {
				sent, sendErr = m.Client.SendMessage(chatID, broadcastText)
			}
			if sendErr != nil {
				failedChats++
				log.Printf("Broadcast failed for chat %d: %v", chatID, sendErr)
				upper := strings.ToUpper(sendErr.Error())
				if strings.Contains(upper, "CHANNEL_PRIVATE") || strings.Contains(upper, "PEER_ID_INVALID") || strings.Contains(upper, "CHAT_ID_INVALID") || strings.Contains(upper, "CHAT_WRITE_FORBIDDEN") || strings.Contains(upper, "no peer with id") {
					_ = database.DeleteServedChat(chatID)
				}
			} else {
				successChats++
				if pin && sent != nil {
					if _, pinErr := m.Client.PinMessage(chatID, sent.ID, &telegram.PinOptions{Silent: true}); pinErr != nil {
						pinFailed++
						log.Printf("Broadcast pin failed for chat %d: %v", chatID, pinErr)
					} else {
						pinned++
					}
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		finalText := fmt.Sprintf("📢 <b>Broadcast completed</b>\n\n👤 <b>Users</b>\n• Success: <code>%d</code>\n• Failed: <code>%d</code>\n• Total: <code>%d</code>\n\n💬 <b>Groups/chats</b>\n• Success: <code>%d</code>\n• Failed: <code>%d</code>\n• Total: <code>%d</code>\n\n📌 <b>Pinned:</b> <code>%d</code>\n📌 <b>Pin failed:</b> <code>%d</code>", successUsers, failedUsers, len(users), successChats, failedChats, len(chats), pinned, pinFailed)
		if statusMsg != nil {
			if _, editErr := statusMsg.Edit(finalText); editErr != nil {
				log.Printf("Could not update broadcast status: %v", editErr)
			}
		} else {
			m.Respond(finalText)
		}
	}()
	return telegram.EndGroup
}
