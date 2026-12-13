package modules

import (
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"🧹 Bluetext Cleaner",
		"cleaner_help",
		"<b>🧹 Bluetext Cleaner</b>\n\n"+
			"Automatically delete /commands sent in chat to keep it clean.\n\n"+
			"• <code>/cleanblue &lt;on/off&gt;</code> – Toggle bluetext cleaning\n"+
			"• <code>/ignoreblue &lt;cmd&gt;</code> – Exempt a command from cleaning\n"+
			"• <code>/unignoreblue &lt;cmd&gt;</code> – Remove exemption\n"+
			"• <code>/listblue</code> – List exempted commands",
	)

	RegisterCmd([]string{"cleanblue"}, "command:cleanblue", cleanBlueCmd)
	RegisterCmd([]string{"ignoreblue"}, "command:ignoreblue", ignoreBlueCmd)
	RegisterCmd([]string{"unignoreblue"}, "command:unignoreblue", unignoreBlueCmd)
	RegisterCmd([]string{"listblue"}, "command:listblue", listBlueCmd)
}

func cleanBlueCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	if arg == "on" {
		_ = database.SetCleanerEnabled(m.ChatID(), true)
		m.Respond("✅ Bluetext cleaner <b>enabled</b>.")
	} else if arg == "off" {
		_ = database.SetCleanerEnabled(m.ChatID(), false)
		m.Respond("❌ Bluetext cleaner <b>disabled</b>.")
	} else {
		m.Respond("⚠️ Usage: <code>/cleanblue on</code> or <code>/cleanblue off</code>")
	}
	return telegram.EndGroup
}

func ignoreBlueCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(m.Args()), "/"))
	if cmd == "" {
		m.Respond("⚠️ Usage: <code>/ignoreblue &lt;cmd&gt;</code>")
		return telegram.EndGroup
	}
	_ = database.AddCleanerIgnore(m.ChatID(), cmd)
	m.Respond(fmt.Sprintf("✅ Exempted <code>/%s</code> from bluetext cleaning.", html.EscapeString(cmd)))
	return telegram.EndGroup
}

func unignoreBlueCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(m.Args()), "/"))
	if cmd == "" {
		m.Respond("⚠️ Usage: <code>/unignoreblue &lt;cmd&gt;</code>")
		return telegram.EndGroup
	}
	_ = database.RemoveCleanerIgnore(m.ChatID(), cmd)
	m.Respond(fmt.Sprintf("✅ Removed <code>/%s</code> exemption.", html.EscapeString(cmd)))
	return telegram.EndGroup
}

func listBlueCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	cfg := database.GetCleaner(m.ChatID())
	if len(cfg.IgnoredCmds) == 0 {
		m.Respond("ℹ️ No commands are exempted from bluetext cleaning.")
		return telegram.EndGroup
	}
	m.Respond("<b>🧹 Exempted Commands:</b>\n<code>/" + strings.Join(cfg.IgnoredCmds, "</code>, <code>/") + "</code>")
	return telegram.EndGroup
}

func handleBluetextCleaner(m *telegram.NewMessage) error {
	if m.IsPrivate() || !strings.HasPrefix(m.Text(), "/") {
		return nil
	}
	cfg := database.GetCleaner(m.ChatID())
	if !cfg.Enabled {
		return nil
	}
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	if slices.Contains(cfg.IgnoredCmds, cmd) {
		return nil
	}
	if _, err := m.Delete(); err == nil {
		return telegram.EndGroup
	}
	return nil
}
