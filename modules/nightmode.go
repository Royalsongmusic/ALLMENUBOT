package modules

import (
	"fmt"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"🌙 Nightmode",
		"nightmode_help",
		"<b>🌙 Nightmode</b>\n\n"+
			"Automatically closes the group at night (12:00 AM – 06:00 AM IST) and reopens it in the morning.\n\n"+
			"• <code>/nightmode &lt;on/off&gt;</code> – Enable or disable nightmode\n"+
			"• <code>/closenow</code> – Immediately close chat for non-admins\n"+
			"• <code>/opennow</code> – Immediately reopen chat",
	)

	RegisterCmd([]string{"nightmode"}, "command:nightmode", nightmodeCmd)
	RegisterCmd([]string{"closenow"}, "command:closenow", closeNowCmd)
	RegisterCmd([]string{"opennow"}, "command:opennow", openNowCmd)
}

func startNightmodeLoop(c *telegram.Client) {
	ist := time.FixedZone("IST", 5*3600+30*60)
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			hour := time.Now().In(ist).Hour()
			shouldClose := hour >= 0 && hour < 6
			chats := database.GetNightmodeChats()
			for _, ch := range chats {
				if shouldClose && !ch.Closed {
					if _, err := c.EditBanned(ch.ChatID, nil, &telegram.BannedOptions{
						Rights: &telegram.ChatBannedRights{SendMessages: true},
					}); err == nil {
						_ = database.SetNightmodeClosed(ch.ChatID, true)
						_, _ = c.SendMessage(ch.ChatID, "🌙 <b>Nightmode Active:</b> Group is now closed until 6:00 AM IST.")
					}
				} else if !shouldClose && ch.Closed {
					if _, err := c.EditBanned(ch.ChatID, nil, &telegram.BannedOptions{
						Rights: &telegram.ChatBannedRights{SendMessages: false},
					}); err == nil {
						_ = database.SetNightmodeClosed(ch.ChatID, false)
						_, _ = c.SendMessage(ch.ChatID, "☀️ <b>Good Morning!</b> Nightmode has ended and the group is now open.")
					}
				}
			}
		}
	}()
}

func nightmodeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "on", "enable":
		_ = database.SetNightmode(m.ChatID(), true)
		m.Respond("🌙 Nightmode <b>enabled</b> (12:00 AM – 6:00 AM IST).")
	case "off", "disable":
		_ = database.SetNightmode(m.ChatID(), false)
		m.Respond("☀️ Nightmode <b>disabled</b>.")
	default:
		status := "disabled"
		if database.IsNightmodeEnabled(m.ChatID()) {
			status = "enabled"
		}
		m.Respond(fmt.Sprintf("🌙 Nightmode is currently <b>%s</b>.\nUse <code>/nightmode on</code> or <code>/nightmode off</code>.", status))
	}
	return telegram.EndGroup
}

func closeNowCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	if _, err := m.Client.EditBanned(m.ChatID(), nil, &telegram.BannedOptions{
		Rights: &telegram.ChatBannedRights{SendMessages: true},
	}); err != nil {
		m.Respond("❌ Failed to close chat.")
		return telegram.EndGroup
	}
	m.Respond("🔒 Chat closed for non-admins.")
	return telegram.EndGroup
}

func openNowCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	if _, err := m.Client.EditBanned(m.ChatID(), nil, &telegram.BannedOptions{
		Rights: &telegram.ChatBannedRights{SendMessages: false},
	}); err != nil {
		m.Respond("❌ Failed to open chat.")
		return telegram.EndGroup
	}
	m.Respond("🔓 Chat opened for all members.")
	return telegram.EndGroup
}
