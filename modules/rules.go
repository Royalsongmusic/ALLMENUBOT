package modules

import (
	"fmt"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"📜 Rules",
		"rules_help",
		"<b>📜 Rules</b>\n\n"+
			"• <code>/rules</code> – View the group's rules\n"+
			"• <code>/setrules &lt;text&gt;</code> – Set group rules (or reply to a message)\n"+
			"• <code>/clearrules</code> – Clear group rules\n"+
			"• <code>/privaterules &lt;on/off&gt;</code> – Send rules in PM instead of group",
	)

	RegisterCmd([]string{"rules"}, "command:rules", rulesCmd)
	RegisterCmd([]string{"setrules"}, "command:setrules", setRulesCmd)
	RegisterCmd([]string{"clearrules"}, "command:clearrules", clearRulesCmd)
	RegisterCmd([]string{"privaterules"}, "command:privaterules", privateRulesCmd)
}

func rulesCmd(m *telegram.NewMessage) error {
	if m.IsPrivate() {
		chatID, ok := ResolveEffectiveChatID(m)
		if !ok {
			return telegram.EndGroup
		}
		r := database.GetRules(chatID)
		if r.Rules == "" {
			m.Respond("ℹ️ No rules have been set for that chat.")
		} else {
			m.Respond(fmt.Sprintf("<b>📜 Group Rules:</b>\n\n%s", r.Rules))
		}
		return telegram.EndGroup
	}
	if CheckCmdDisabled(m, "rules") {
		return telegram.EndGroup
	}
	r := database.GetRules(m.ChatID())
	if r.Rules == "" {
		m.Respond("ℹ️ No rules have been set for this chat yet.")
		return telegram.EndGroup
	}
	if r.Private {
		keyboard := telegram.Button.Keyboard(
			telegram.Button.Row(
				telegram.Button.URL("📜 Read Rules", fmt.Sprintf("https://t.me/%s?start=rules_%d", m.Client.Me().Username, m.ChatID())),
			),
		)
		m.Respond("📜 Tap below to view the group rules in PM:", telegram.SendOptions{ReplyMarkup: keyboard})
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("<b>📜 Group Rules:</b>\n\n%s", r.Rules))
	return telegram.EndGroup
}

func setRulesCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	text := strings.TrimSpace(m.Args())
	if text == "" && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			text = rep.Text()
		}
	}
	if text == "" {
		m.Respond("⚠️ Provide rules text or reply to a message.")
		return telegram.EndGroup
	}
	_ = database.SetRules(m.ChatID(), text)
	m.Respond("✅ Group rules updated!")
	return telegram.EndGroup
}

func clearRulesCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.ClearRules(m.ChatID())
	m.Respond("✅ Group rules cleared.")
	return telegram.EndGroup
}

func privateRulesCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	if arg == "on" {
		_ = database.SetPrivateRules(m.ChatID(), true)
		m.Respond("✅ Rules will now be sent in PM.")
	} else if arg == "off" {
		_ = database.SetPrivateRules(m.ChatID(), false)
		m.Respond("❌ Rules will now be sent in the group.")
	} else {
		m.Respond("⚠️ Usage: <code>/privaterules on</code> or <code>/privaterules off</code>")
	}
	return telegram.EndGroup
}
