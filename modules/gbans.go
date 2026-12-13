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
		"🌐 Global Bans",
		"gbans_help",
		"<b>🌐 Global Bans (Anti-Spam)</b>\n\n"+
			"• <code>/gban &lt;user&gt; [reason]</code> – Globally ban a user (Sudo/Support)\n"+
			"• <code>/ungban &lt;user&gt;</code> – Remove a global ban\n"+
			"• <code>/gbanlist</code> – List all globally banned users",
	)

	RegisterCmd([]string{"gban"}, "command:gban", gbanCmd)
	RegisterCmd([]string{"ungban"}, "command:ungban", ungbanCmd)
	RegisterCmd([]string{"gbanlist"}, "command:gbanlist", gbanListCmd)
}

func gbanCmd(m *telegram.NewMessage) error {
	if !IsSupportOrAbove(m.SenderID()) {
		m.Respond("❌ Only Sudo/Support users can execute global bans.")
		return telegram.EndGroup
	}
	userID, userObj, reason := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to gban.")
		return telegram.EndGroup
	}
	if IsElevatedAny(userID) || userID == m.Client.Me().ID {
		m.Respond("❌ Cannot gban an elevated user or myself.")
		return telegram.EndGroup
	}
	if reason == "" {
		reason = "Global Ban"
	}

	_ = database.AddGBan(userID, m.SenderID(), reason)
	chats, err := database.GetServedChats()
	bannedCount := 0
	if err == nil {
		for _, cid := range chats {
			if _, err := m.Client.EditBanned(cid, userID, &telegram.BannedOptions{Ban: true}); err == nil {
				bannedCount++
			}
		}
	}
	m.Respond(fmt.Sprintf("🌐 <b>Globally Banned</b> %s in <b>%d</b> chats.\n<b>Reason:</b> %s", MentionUser(userObj, userID), bannedCount, html.EscapeString(reason)))
	return telegram.EndGroup
}

func ungbanCmd(m *telegram.NewMessage) error {
	if !IsSupportOrAbove(m.SenderID()) {
		m.Respond("❌ Only Sudo/Support users can remove global bans.")
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to ungban.")
		return telegram.EndGroup
	}
	_ = database.RemoveGBan(userID)
	chats, err := database.GetServedChats()
	unbannedCount := 0
	if err == nil {
		for _, cid := range chats {
			if _, err := m.Client.EditBanned(cid, userID, &telegram.BannedOptions{Unban: true}); err == nil {
				unbannedCount++
			}
		}
	}
	m.Respond(fmt.Sprintf("✅ <b>Globally Unbanned</b> %s in <b>%d</b> chats.", MentionUser(userObj, userID), unbannedCount))
	return telegram.EndGroup
}

func gbanListCmd(m *telegram.NewMessage) error {
	if !IsSupportOrAbove(m.SenderID()) {
		return telegram.EndGroup
	}
	list := database.ListGBans()
	if len(list) == 0 {
		m.Respond("ℹ️ No users are currently globally banned.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>🌐 Globally Banned Users (%d):</b>\n\n", len(list)))
	for i, g := range list {
		if i >= 50 {
			sb.WriteString(fmt.Sprintf("\n<i>...and %d more</i>", len(list)-50))
			break
		}
		sb.WriteString(fmt.Sprintf("• <code>%d</code> — %s\n", g.UserID, html.EscapeString(g.Reason)))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}
