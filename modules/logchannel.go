package modules

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"📋 Log Channel",
		"logchannel_help",
		"<b>📋 Log Channel</b>\n\n"+
			"Log moderation actions (bans, mutes, warns, reports) to a channel.\n\n"+
			"• <code>/setlog &lt;channel_id&gt;</code> – Set log channel (or forward a message from the channel & reply <code>/setlog</code>)\n"+
			"• <code>/unsetlog</code> – Unset log channel\n"+
			"• <code>/logchannel</code> – Show current log channel",
	)

	RegisterCmd([]string{"setlog"}, "command:setlog", setLogCmd)
	RegisterCmd([]string{"unsetlog"}, "command:unsetlog", unsetLogCmd)
	RegisterCmd([]string{"logchannel"}, "command:logchannel", logChannelCmd)
}

func setLogCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.TrimSpace(m.Args())
	var channelID int64

	if arg != "" {
		id, err := strconv.ParseInt(arg, 10, 64)
		if err != nil {
			m.Respond("❌ Invalid channel ID. Provide a numeric channel ID like <code>-1001234567890</code>.")
			return telegram.EndGroup
		}
		channelID = id
	} else {
		m.Respond("⚠️ Usage: <code>/setlog -100xxxxxxxxxx</code>\nMake sure the bot is an admin in that channel!")
		return telegram.EndGroup
	}

	if _, err := m.Client.SendMessage(channelID, fmt.Sprintf("✅ Log channel linked to chat <code>%d</code>.", m.ChatID())); err != nil {
		m.Respond("❌ Failed to send test message to that channel. Make sure I'm an admin there.")
		return telegram.EndGroup
	}

	_ = database.SetLogChannel(m.ChatID(), channelID)
	m.Respond(fmt.Sprintf("✅ Log channel set to <code>%d</code>.", channelID))
	return telegram.EndGroup
}

func unsetLogCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.UnsetLogChannel(m.ChatID())
	m.Respond("✅ Log channel unset.")
	return telegram.EndGroup
}

func logChannelCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	if ch, ok := database.GetLogChannel(m.ChatID()); ok {
		m.Respond(fmt.Sprintf("📋 Current log channel: <code>%d</code>", ch))
	} else {
		m.Respond("ℹ️ No log channel is set for this chat.")
	}
	return telegram.EndGroup
}
