package modules

import (
	"fmt"
	"html"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"🛡️ Security+",
		"security_help",
		"<b>🛡️ Advanced Group Security</b>\n\n"+
			"• <code>/antichannel &lt;on/off&gt;</code> – Delete messages sent as channels\n"+
			"• <code>/antiraid &lt;on/off&gt;</code> – Auto-kick new joiners during raid mode\n"+
			"• <code>/fsub &lt;@channel&gt;</code> / <code>/rmfsub</code> – Force users to join a channel before chatting\n"+
			"• <code>/captcha &lt;on/off&gt;</code> – Toggle join verification captcha\n"+
			"• <code>/autodemote &lt;on/off&gt;</code> – Toggle auto-demote protection\n"+
			"• <code>/chatbot &lt;on/off&gt;</code> – Toggle AI/fun chatbot replies",
	)

	RegisterCmd([]string{"antichannel"}, "command:antichannel", toggleExtraFieldCmd("anti_channel", "AntiChannel"))
	RegisterCmd([]string{"antiraid"}, "command:antiraid", toggleExtraFieldCmd("anti_raid", "AntiRaid"))
	RegisterCmd([]string{"captcha"}, "command:captcha", toggleExtraFieldCmd("captcha", "Captcha"))
	RegisterCmd([]string{"autodemote"}, "command:autodemote", toggleExtraFieldCmd("auto_demote", "AutoDemote"))
	RegisterCmd([]string{"chatbot"}, "command:chatbot", toggleExtraFieldCmd("chatbot", "Chatbot"))
	RegisterCmd([]string{"fsub"}, "command:fsub", fsubCmd)
	RegisterCmd([]string{"rmfsub"}, "command:rmfsub", rmfsubCmd)
}

func toggleExtraFieldCmd(field, label string) func(*telegram.NewMessage) error {
	return func(m *telegram.NewMessage) error {
		if !RequireGroupAdmin(m) {
			return telegram.EndGroup
		}
		arg := strings.ToLower(strings.TrimSpace(m.Args()))
		if arg == "on" {
			_ = database.SetGroupExtraField(m.ChatID(), field, true)
			m.Respond(fmt.Sprintf("✅ <b>%s</b> enabled.", label))
		} else if arg == "off" {
			_ = database.SetGroupExtraField(m.ChatID(), field, false)
			m.Respond(fmt.Sprintf("❌ <b>%s</b> disabled.", label))
		} else {
			m.Respond(fmt.Sprintf("⚠️ Usage: <code>/%s on</code> or <code>/%s off</code>", strings.ToLower(label), strings.ToLower(label)))
		}
		return telegram.EndGroup
	}
}

func fsubCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	ch := strings.TrimSpace(m.Args())
	if ch == "" {
		ext := database.GetGroupExtras(m.ChatID())
		if ext.FSubChannel == "" {
			m.Respond("⚠️ Usage: <code>/fsub @channelusername</code>")
		} else {
			m.Respond(fmt.Sprintf("📢 Current F-Sub channel: <code>%s</code>", html.EscapeString(ext.FSubChannel)))
		}
		return telegram.EndGroup
	}
	_ = database.SetGroupExtraField(m.ChatID(), "fsub_channel", ch)
	m.Respond(fmt.Sprintf("✅ Force-Subscribe enabled for <code>%s</code>. Make sure I'm an admin in that channel!", html.EscapeString(ch)))
	return telegram.EndGroup
}

func rmfsubCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.SetGroupExtraField(m.ChatID(), "fsub_channel", "")
	m.Respond("✅ Force-Subscribe disabled.")
	return telegram.EndGroup
}

func handleSecurityExtras(m *telegram.NewMessage) error {
	if m.IsPrivate() {
		return nil
	}
	ext := database.GetGroupExtras(m.ChatID())

	// AntiChannel: if message is sent by a channel (Sender == nil or SenderChat != nil)
	if ext.AntiChannel && m.Sender == nil {
		_, _ = m.Delete()
		return telegram.EndGroup
	}

	// Force Subscribe check
	if ext.FSubChannel != "" && m.Sender != nil && !IsUserProtected(m.Client, m.ChatID(), m.SenderID()) {
		_, err := m.Client.GetChatMember(ext.FSubChannel, m.SenderID())
		if err != nil {
			_, _ = m.Delete()
			uname := strings.TrimPrefix(ext.FSubChannel, "@")
			markup := telegram.Button.Keyboard(
				telegram.Button.Row(
					telegram.Button.URL("📢 Join Channel", "https://t.me/"+uname),
				),
			)
			_, _ = m.Respond(fmt.Sprintf("⚠️ %s, please join <b>%s</b> before sending messages here!", MentionUser(m.Sender, m.SenderID()), html.EscapeString(ext.FSubChannel)), telegram.SendOptions{ReplyMarkup: markup})
			return telegram.EndGroup
		}
	}

	return nil
}
