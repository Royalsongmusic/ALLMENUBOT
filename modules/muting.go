package modules

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

func init() {
	AddHelp(
		"🔇 Muting",
		"muting_help",
		"<b>🔇 Muting</b>\n\n"+
			"• <code>/mute &lt;user&gt; [reason]</code> – Mute a user\n"+
			"• <code>/dmute &lt;user&gt; [reason]</code> – Delete replied message & mute\n"+
			"• <code>/smute &lt;user&gt; [reason]</code> – Silently mute a user\n"+
			"• <code>/tmute &lt;user&gt; &lt;1m/2h/3d&gt; [reason]</code> – Temporarily mute\n"+
			"• <code>/unmute &lt;user&gt;</code> – Unmute a user",
	)

	RegisterCmd([]string{"mute", "smute", "dmute"}, "command:(mute|smute|dmute)", muteCmd)
	RegisterCmd([]string{"tmute"}, "command:tmute", tmuteCmd)
	RegisterCmd([]string{"unmute"}, "command:unmute", unmuteCmd)
}

func muteCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	silent := cmd == "smute"
	delReply := cmd == "dmute"

	userID, userObj, reason := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to mute.")
		return telegram.EndGroup
	}
	if userID == m.Client.Me().ID || IsUserProtected(m.Client, m.ChatID(), userID) {
		m.Respond("❌ Cannot mute this user.")
		return telegram.EndGroup
	}

	if delReply && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			rep.Delete()
		}
	}
	if silent {
		m.Delete()
	}

	if _, err := m.Client.EditBanned(m.ChatID(), userID, &telegram.BannedOptions{Mute: true}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to mute user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}

	mention := MentionUser(userObj, userID)
	if !silent {
		msg := fmt.Sprintf("🔇 <b>Muted</b> %s", mention)
		if reason != "" {
			msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(reason))
		}
		m.Respond(msg)
	}
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("🔇 <b>#MUTE</b>\n<b>Admin:</b> %s\n<b>User:</b> %s (<code>%d</code>)\n<b>Reason:</b> %s", MentionUser(m.Sender, m.SenderID()), mention, userID, html.EscapeString(reason)))
	return telegram.EndGroup
}

func tmuteCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, rest := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Usage: <code>/tmute &lt;user&gt; &lt;1m/2h/3d&gt; [reason]</code>")
		return telegram.EndGroup
	}
	if userID == m.Client.Me().ID || IsUserProtected(m.Client, m.ChatID(), userID) {
		m.Respond("❌ Cannot temporarily mute this user.")
		return telegram.EndGroup
	}

	parts := strings.Fields(rest)
	if len(parts) == 0 {
		m.Respond("⚠️ Please specify a duration, e.g. <code>10m</code>, <code>2h</code>, <code>3d</code>.")
		return telegram.EndGroup
	}
	dur, ok := ParseDuration(parts[0])
	if !ok {
		m.Respond("❌ Invalid duration format. Use e.g. <code>10m</code>, <code>2h</code>, <code>3d</code>, <code>1w</code>.")
		return telegram.EndGroup
	}
	reason := strings.TrimSpace(strings.Join(parts[1:], " "))
	until := int32(time.Now().Add(dur).Unix())

	if _, err := m.Client.EditBanned(m.ChatID(), userID, &telegram.BannedOptions{
		Mute:   true,
		Rights: &telegram.ChatBannedRights{SendMessages: true, UntilDate: until},
	}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to temp-mute user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}

	mention := MentionUser(userObj, userID)
	msg := fmt.Sprintf("⏳ <b>Temp-Muted</b> %s for <code>%s</code>", mention, parts[0])
	if reason != "" {
		msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(reason))
	}
	m.Respond(msg)
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("⏳ <b>#TMUTE</b>\n<b>Admin:</b> %s\n<b>User:</b> %s (<code>%d</code>)\n<b>Duration:</b> %s\n<b>Reason:</b> %s", MentionUser(m.Sender, m.SenderID()), mention, userID, parts[0], html.EscapeString(reason)))
	return telegram.EndGroup
}

func unmuteCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to unmute.")
		return telegram.EndGroup
	}
	if _, err := m.Client.EditBanned(m.ChatID(), userID, &telegram.BannedOptions{Unmute: true}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to unmute user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	mention := MentionUser(userObj, userID)
	m.Respond(fmt.Sprintf("🔊 <b>Unmuted</b> %s", mention))
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("🔊 <b>#UNMUTE</b>\n<b>Admin:</b> %s\n<b>User:</b> %s (<code>%d</code>)", MentionUser(m.Sender, m.SenderID()), mention, userID))
	return telegram.EndGroup
}
