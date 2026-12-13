package modules

import (
	"fmt"
	"html"
	"math/rand"
	"strconv"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"📊 Chat Stats & Dev",
		"statsdev_help",
		"<b>📊 Chat Stats & Extra Dev</b>\n\n"+
			"• <code>/chatstats</code> – Top active members in this chat\n"+
			"• <code>/mystats</code> – Your message count in this chat\n"+
			"• <code>/resetstats</code> – Reset chat message stats (Admin)\n"+
			"• <code>/leave [chat_id]</code> – Leave a group (Owner/Sudo)\n"+
			"• <code>/groups</code> – Total served groups & users (Owner/Sudo)",
	)

	RegisterCmd([]string{"chatstats"}, "command:chatstats", chatStatsCmd)
	RegisterCmd([]string{"mystats"}, "command:mystats", myStatsCmd)
	RegisterCmd([]string{"resetstats"}, "command:resetstats", resetStatsCmd)
	RegisterCmd([]string{"leave"}, "command:leave", leaveChatCmd)
	RegisterCmd([]string{"groups"}, "command:groups", groupsCountCmd)
}

func chatStatsCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "chatstats") {
		return telegram.EndGroup
	}
	top := database.GetTopChatStats(m.ChatID(), 10)
	if len(top) == 0 {
		m.Respond("ℹ️ No chat statistics recorded yet.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString("<b>📊 Top Active Members:</b>\n\n")
	for i, s := range top {
		u, _ := m.Client.GetUser(s.UserID)
		sb.WriteString(fmt.Sprintf("%d. %s — <b>%d</b> msgs\n", i+1, MentionUser(u, s.UserID), s.Messages))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func myStatsCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	count := database.GetUserChatStat(m.ChatID(), m.SenderID())
	m.Respond(fmt.Sprintf("📊 %s, you have sent <b>%d</b> messages in this chat.", MentionUser(m.Sender, m.SenderID()), count))
	return telegram.EndGroup
}

func resetStatsCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.ResetChatStats(m.ChatID())
	m.Respond("🗑️ Chat statistics have been reset.")
	return telegram.EndGroup
}

func leaveChatCmd(m *telegram.NewMessage) error {
	if !IsOwnerOrSudo(m.SenderID()) {
		return telegram.EndGroup
	}
	chatID := m.ChatID()
	if arg := strings.TrimSpace(m.Args()); arg != "" {
		if id, err := strconv.ParseInt(arg, 10, 64); err == nil {
			chatID = id
		}
	}
	_, _ = m.Client.SendMessage(chatID, "👋 Leaving this chat by developer request.")
	if err := m.Client.LeaveChannel(chatID); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to leave: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	if chatID != m.ChatID() {
		m.Respond(fmt.Sprintf("✅ Left chat <code>%d</code>.", chatID))
	}
	return telegram.EndGroup
}

func groupsCountCmd(m *telegram.NewMessage) error {
	if !IsOwnerOrSudo(m.SenderID()) {
		return telegram.EndGroup
	}
	chats, _ := database.GetServedChats()
	users, _ := database.GetServedUsers()
	m.Respond(fmt.Sprintf("🌐 <b>Bot Network</b>\n• Served Chats: <b>%d</b>\n• Served Users: <b>%d</b>", len(chats), len(users)))
	return telegram.EndGroup
}

func handleChatStatInc(m *telegram.NewMessage) error {
	if !m.IsPrivate() && m.Sender != nil && !m.Sender.Bot {
		go database.IncChatStat(m.ChatID(), m.SenderID())
	}
	return nil
}

var chatbotReplies = []string{
	"Meow! 😺 How's it going?",
	"Interesting... tell me more! 👀",
	"Haha, that's actually funny 😄",
	"I'm just a guardian cat keeping the chat safe 🐾",
	"Wait really?! No way! 🤯",
	"Agreed! 💯",
}

func handleChatbotReply(m *telegram.NewMessage) error {
	if m.IsPrivate() || !m.IsReply() || m.Text() == "" {
		return nil
	}
	if m.Sender != nil && m.Sender.Bot {
		return nil
	}
	ext := database.GetGroupExtras(m.ChatID())
	if !ext.Chatbot {
		return nil
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Sender == nil || BotInfo == nil || rep.Sender.ID != BotInfo.ID {
		return nil
	}
	_, _ = m.Reply(chatbotReplies[rand.Intn(len(chatbotReplies))])
	return nil
}
