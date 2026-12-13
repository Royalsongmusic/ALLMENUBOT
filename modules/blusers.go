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
		"🚷 Ignored Users",
		"blusers_help",
		"<b>🚷 Blacklist / Ignore Users</b>\n\n"+
			"• <code>/ignore &lt;user&gt; [reason]</code> – Globally ignore a user (Sudo)\n"+
			"• <code>/notice &lt;user&gt;</code> – Stop ignoring a user\n"+
			"• <code>/ignoredlist</code> – List globally ignored users",
	)

	RegisterCmd([]string{"ignore"}, "command:ignore", ignoreUserCmd)
	RegisterCmd([]string{"notice"}, "command:notice", noticeUserCmd)
	RegisterCmd([]string{"ignoredlist"}, "command:ignoredlist", ignoredListCmd)
}

func ignoreUserCmd(m *telegram.NewMessage) error {
	if !IsOwnerOrSudo(m.SenderID()) {
		m.Respond("❌ Only Bot Owners or Sudo users can ignore users.")
		return telegram.EndGroup
	}
	uid, uobj, reason := ExtractUserAndReason(m)
	if uid == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username.")
		return telegram.EndGroup
	}
	if IsElevatedAny(uid) {
		m.Respond("❌ Cannot ignore an elevated user.")
		return telegram.EndGroup
	}
	_ = database.IgnoreUser(uid, reason)
	m.Respond(fmt.Sprintf("🚷 Ignored %s.", MentionUser(uobj, uid)))
	return telegram.EndGroup
}

func noticeUserCmd(m *telegram.NewMessage) error {
	if !IsOwnerOrSudo(m.SenderID()) {
		m.Respond("❌ Only Bot Owners or Sudo users can unignore users.")
		return telegram.EndGroup
	}
	uid, uobj, _ := ExtractUserAndReason(m)
	if uid == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username.")
		return telegram.EndGroup
	}
	_ = database.UnignoreUser(uid)
	m.Respond(fmt.Sprintf("✅ Noticing %s again.", MentionUser(uobj, uid)))
	return telegram.EndGroup
}

func ignoredListCmd(m *telegram.NewMessage) error {
	if !IsOwnerOrSudo(m.SenderID()) {
		return telegram.EndGroup
	}
	list := database.ListIgnoredUsers()
	if len(list) == 0 {
		m.Respond("ℹ️ No users are currently ignored.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>🚷 Ignored Users (%d):</b>\n\n", len(list)))
	for _, u := range list {
		sb.WriteString(fmt.Sprintf("• <code>%d</code> — %s\n", u.UserID, html.EscapeString(u.Reason)))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}
