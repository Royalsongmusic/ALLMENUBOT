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
		"🚫 Blacklist",
		"blacklist_help",
		"<b>🚫 Word Blacklist</b>\n\n"+
			"• <code>/addblacklist &lt;word1 word2 ...&gt;</code> – Blacklist words\n"+
			"• <code>/unblacklist &lt;word1 word2 ...&gt;</code> – Remove words from blacklist\n"+
			"• <code>/blacklist</code> – List blacklisted words\n"+
			"• <code>/blacklistmode &lt;delete/warn/ban/mute/kick&gt;</code> – Set action when triggered",
	)

	RegisterCmd([]string{"addblacklist"}, "command:addblacklist", addBlacklistCmd)
	RegisterCmd([]string{"unblacklist"}, "command:unblacklist", unBlacklistCmd)
	RegisterCmd([]string{"blacklist"}, "command:blacklist", listBlacklistCmd)
	RegisterCmd([]string{"blacklistmode"}, "command:blacklistmode", blacklistModeCmd)
}

func addBlacklistCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	words := strings.Fields(m.Args())
	if len(words) == 0 {
		m.Respond("⚠️ Usage: <code>/addblacklist word1 word2 ...</code>")
		return telegram.EndGroup
	}
	_ = database.AddBlacklistWords(m.ChatID(), words)
	m.Respond(fmt.Sprintf("✅ Added <b>%d</b> word(s) to the blacklist.", len(words)))
	return telegram.EndGroup
}

func unBlacklistCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	words := strings.Fields(m.Args())
	if len(words) == 0 {
		m.Respond("⚠️ Usage: <code>/unblacklist word1 word2 ...</code>")
		return telegram.EndGroup
	}
	_ = database.RemoveBlacklistWords(m.ChatID(), words)
	m.Respond(fmt.Sprintf("✅ Removed <b>%d</b> word(s) from the blacklist.", len(words)))
	return telegram.EndGroup
}

func listBlacklistCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "blacklist") {
		return telegram.EndGroup
	}
	bl := database.GetBlacklist(m.ChatID())
	if len(bl.Words) == 0 {
		m.Respond("ℹ️ No blacklisted words in this chat.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>🚫 Blacklisted Words (mode: %s):</b>\n\n", bl.Mode))
	for _, w := range bl.Words {
		sb.WriteString(fmt.Sprintf("• <code>%s</code>\n", html.EscapeString(w)))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func blacklistModeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	mode := strings.ToLower(strings.TrimSpace(m.Args()))
	switch mode {
	case "delete", "warn", "ban", "mute", "kick":
		_ = database.SetBlacklistMode(m.ChatID(), mode)
		m.Respond(fmt.Sprintf("✅ Blacklist mode set to <b>%s</b>.", mode))
	default:
		m.Respond("⚠️ Valid modes: <code>delete</code>, <code>warn</code>, <code>ban</code>, <code>mute</code>, <code>kick</code>")
	}
	return telegram.EndGroup
}

func handleBlacklistMessage(m *telegram.NewMessage) error {
	if m.IsPrivate() || m.Text() == "" {
		return nil
	}
	bl := database.GetBlacklist(m.ChatID())
	if len(bl.Words) == 0 {
		return nil
	}
	if IsUserProtected(m.Client, m.ChatID(), m.SenderID()) {
		return nil
	}
	lower := strings.ToLower(m.Text())
	matched := ""
	for _, w := range bl.Words {
		if strings.Contains(lower, w) {
			matched = w
			break
		}
	}
	if matched == "" {
		return nil
	}

	_, _ = m.Delete()
	switch bl.Mode {
	case "ban":
		_, _ = m.Client.EditBanned(m.ChatID(), m.SenderID(), &telegram.BannedOptions{Ban: true})
		_, _ = m.Respond(fmt.Sprintf("🔨 %s was <b>banned</b> for using a blacklisted word.", MentionUser(m.Sender, m.SenderID())))
	case "mute":
		_, _ = m.Client.EditBanned(m.ChatID(), m.SenderID(), &telegram.BannedOptions{Mute: true})
		_, _ = m.Respond(fmt.Sprintf("🔇 %s was <b>muted</b> for using a blacklisted word.", MentionUser(m.Sender, m.SenderID())))
	case "kick":
		_, _ = m.Client.KickParticipant(m.ChatID(), m.SenderID())
		_, _ = m.Respond(fmt.Sprintf("👢 %s was <b>kicked</b> for using a blacklisted word.", MentionUser(m.Sender, m.SenderID())))
	case "warn":
		count, _, _ := database.AddWarn(m.ChatID(), m.SenderID(), "Blacklisted word: "+matched)
		ws := database.GetWarnSettings(m.ChatID())
		_, _ = m.Respond(fmt.Sprintf("⚠️ %s warned (%d/%d) for using a blacklisted word.", MentionUser(m.Sender, m.SenderID()), count, ws.Limit))
	}
	return telegram.EndGroup
}
