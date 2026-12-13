package modules

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config/helpers"
	"main/database"
)

func init() {
	AddHelp(
		"🔗 Connect",
		"connect_help",
		"<b>🔗 Connections</b>\n\n"+
			"Manage a group from PM by connecting to it.\n\n"+
			"• <code>/connect [chat_id]</code> – Connect to a group (use in group or with ID in PM)\n"+
			"• <code>/disconnect</code> – Disconnect from the current group\n"+
			"• <code>/connection</code> – Show currently connected group ID",
	)

	RegisterCmd([]string{"connect"}, "command:connect", connectCmd)
	RegisterCmd([]string{"disconnect"}, "command:disconnect", disconnectCmd)
	RegisterCmd([]string{"connection"}, "command:connection", connectionStatusCmd)
}

func connectCmd(m *telegram.NewMessage) error {
	var chatID int64
	if !m.IsPrivate() {
		if !RequireGroupAdmin(m) {
			return telegram.EndGroup
		}
		chatID = m.ChatID()
	} else {
		arg := strings.TrimSpace(m.Args())
		id, err := strconv.ParseInt(arg, 10, 64)
		if err != nil {
			m.Respond("⚠️ Usage in PM: <code>/connect -100xxxxxxxxxx</code>")
			return telegram.EndGroup
		}
		isAdm, err := helpers.IsChatAdmin(m.Client, id, m.SenderID())
		if err != nil || (!isAdm && !IsOwnerOrSudo(m.SenderID())) {
			m.Respond("❌ You must be an admin in that group to connect.")
			return telegram.EndGroup
		}
		chatID = id
	}

	_ = database.SetConnection(m.SenderID(), chatID)
	m.Respond(fmt.Sprintf("🔗 Connected to chat <code>%d</code>.", chatID))
	return telegram.EndGroup
}

func disconnectCmd(m *telegram.NewMessage) error {
	_ = database.ClearConnection(m.SenderID())
	m.Respond("🔌 Disconnected from chat.")
	return telegram.EndGroup
}

func connectionStatusCmd(m *telegram.NewMessage) error {
	if chatID, ok := database.GetConnection(m.SenderID()); ok {
		m.Respond(fmt.Sprintf("🔗 Currently connected to chat <code>%d</code>.", chatID))
	} else {
		m.Respond("ℹ️ You are not connected to any chat.")
	}
	return telegram.EndGroup
}
