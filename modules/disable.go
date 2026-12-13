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
		"🚫 Disable",
		"disable_help",
		"<b>🚫 Disable Commands</b>\n\n"+
			"Disable or enable specific bot commands for non-admins in your group.\n\n"+
			"• <code>/disable &lt;cmd&gt;</code> – Disable a command\n"+
			"• <code>/enable &lt;cmd&gt;</code> – Re-enable a command\n"+
			"• <code>/cmds</code> or <code>/listcmds</code> – List disabled commands",
	)

	RegisterCmd([]string{"disable"}, "command:disable", disableCmd)
	RegisterCmd([]string{"enable"}, "command:enable", enableCmd)
	RegisterCmd([]string{"cmds", "listcmds"}, "command:(cmds|listcmds)", listDisabledCmds)
}

func disableCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(m.Args()), "/"))
	if cmd == "" {
		m.Respond("⚠️ Usage: <code>/disable &lt;command&gt;</code>")
		return telegram.EndGroup
	}
	_ = database.DisableCmd(m.ChatID(), cmd)
	m.Respond(fmt.Sprintf("✅ Disabled command <code>/%s</code> for non-admins.", html.EscapeString(cmd)))
	return telegram.EndGroup
}

func enableCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(m.Args()), "/"))
	if cmd == "" {
		m.Respond("⚠️ Usage: <code>/enable &lt;command&gt;</code>")
		return telegram.EndGroup
	}
	_ = database.EnableCmd(m.ChatID(), cmd)
	m.Respond(fmt.Sprintf("✅ Enabled command <code>/%s</code>.", html.EscapeString(cmd)))
	return telegram.EndGroup
}

func listDisabledCmds(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	cmds := database.GetDisabledCmds(m.ChatID())
	if len(cmds) == 0 {
		m.Respond("ℹ️ No commands are disabled in this chat.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString("<b>🚫 Disabled Commands:</b>\n\n")
	for _, c := range cmds {
		sb.WriteString(fmt.Sprintf("• <code>/%s</code>\n", html.EscapeString(c)))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}
