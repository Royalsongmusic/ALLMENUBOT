package modules

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

type floodTracker struct {
	mu    sync.Mutex
	state map[int64]*floodEntry // chatID -> entry
}

type floodEntry struct {
	userID int64
	count  int
	last   time.Time
}

var chatFlood = &floodTracker{
	state: make(map[int64]*floodEntry),
}

func init() {
	AddHelp(
		"🌊 Anti-Flood",
		"antiflood_help",
		"<b>🌊 Anti-Flood</b>\n\n"+
			"Automatically action users who send too many consecutive messages.\n\n"+
			"• <code>/setflood &lt;count/off&gt;</code> – Set consecutive message limit (0 or off to disable)\n"+
			"• <code>/setfloodmode &lt;ban/mute/kick&gt;</code> – Set action when flood limit is reached\n"+
			"• <code>/flood</code> – View current anti-flood settings",
	)

	RegisterCmd([]string{"setflood"}, "command:setflood", setFloodCmd)
	RegisterCmd([]string{"setfloodmode"}, "command:setfloodmode", setFloodModeCmd)
	RegisterCmd([]string{"flood"}, "command:flood", floodStatusCmd)
}

func setFloodCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	if arg == "off" || arg == "no" || arg == "0" {
		_ = database.SetFloodLimit(m.ChatID(), 0)
		m.Respond("❌ Anti-flood disabled.")
		return telegram.EndGroup
	}
	n, err := strconv.Atoi(arg)
	if err != nil || n < 2 || n > 100 {
		m.Respond("⚠️ Provide a number between 2 and 100, or <code>off</code>.")
		return telegram.EndGroup
	}
	_ = database.SetFloodLimit(m.ChatID(), n)
	m.Respond(fmt.Sprintf("✅ Anti-flood limit set to <b>%d</b> consecutive messages.", n))
	return telegram.EndGroup
}

func setFloodModeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	mode := strings.ToLower(strings.TrimSpace(m.Args()))
	switch mode {
	case "ban", "mute", "kick":
		_ = database.SetFloodMode(m.ChatID(), mode)
		m.Respond(fmt.Sprintf("✅ Anti-flood mode set to <b>%s</b>.", mode))
	default:
		m.Respond("⚠️ Valid modes: <code>ban</code>, <code>mute</code>, <code>kick</code>")
	}
	return telegram.EndGroup
}

func floodStatusCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "flood") {
		return telegram.EndGroup
	}
	cfg := database.GetFloodConfig(m.ChatID())
	if cfg.Limit <= 0 {
		m.Respond("ℹ️ Anti-flood is currently <b>disabled</b>.")
	} else {
		m.Respond(fmt.Sprintf("🌊 Anti-flood is set to <b>%d</b> messages (mode: <b>%s</b>).", cfg.Limit, cfg.Mode))
	}
	return telegram.EndGroup
}

func handleAntiFlood(m *telegram.NewMessage) error {
	if m.IsPrivate() {
		return nil
	}
	cfg := database.GetFloodConfig(m.ChatID())
	if cfg.Limit <= 0 {
		return nil
	}
	if IsUserProtected(m.Client, m.ChatID(), m.SenderID()) {
		return nil
	}

	now := time.Now()
	chatFlood.mu.Lock()
	entry, ok := chatFlood.state[m.ChatID()]
	if !ok || entry.userID != m.SenderID() || now.Sub(entry.last) > 15*time.Second {
		chatFlood.state[m.ChatID()] = &floodEntry{userID: m.SenderID(), count: 1, last: now}
		chatFlood.mu.Unlock()
		return nil
	}
	entry.count++
	entry.last = now
	triggered := entry.count >= cfg.Limit
	if triggered {
		entry.count = 0
	}
	chatFlood.mu.Unlock()

	if !triggered {
		return nil
	}

	mention := MentionUser(m.Sender, m.SenderID())
	switch cfg.Mode {
	case "ban":
		_, _ = m.Client.EditBanned(m.ChatID(), m.SenderID(), &telegram.BannedOptions{Ban: true})
		_, _ = m.Respond(fmt.Sprintf("🌊 %s has been <b>banned</b> for flooding!", mention))
	case "kick":
		_, _ = m.Client.KickParticipant(m.ChatID(), m.SenderID())
		_, _ = m.Respond(fmt.Sprintf("🌊 %s has been <b>kicked</b> for flooding!", mention))
	default:
		_, _ = m.Client.EditBanned(m.ChatID(), m.SenderID(), &telegram.BannedOptions{Mute: true})
		_, _ = m.Respond(fmt.Sprintf("🌊 %s has been <b>muted</b> for flooding!", mention))
	}
	return telegram.EndGroup
}
