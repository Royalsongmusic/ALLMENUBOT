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
		"🔨 Bans",
		"bans_help",
		"<b>🔨 Bans & Kicks</b>\n\n"+
			"• <code>/ban &lt;user&gt; [reason]</code> – Ban a user\n"+
			"• <code>/dban &lt;user&gt; [reason]</code> – Delete replied message & ban\n"+
			"• <code>/sban &lt;user&gt; [reason]</code> – Silently ban a user\n"+
			"• <code>/tban &lt;user&gt; &lt;1m/2h/3d&gt; [reason]</code> – Temporarily ban a user\n"+
			"• <code>/unban &lt;user&gt;</code> – Unban a user\n"+
			"• <code>/kick &lt;user&gt; [reason]</code> – Kick a user\n"+
			"• <code>/dkick &lt;user&gt; [reason]</code> – Delete replied message & kick\n"+
			"• <code>/kickme</code> – Kick yourself from the group\n"+
			"• <code>/roar</code> – Unban yourself if you are an admin? No, fun roar/kick",
	)

	RegisterCmd([]string{"ban", "sban", "dban"}, "command:(ban|sban|dban)", banCmd)
	RegisterCmd([]string{"tban"}, "command:tban", tbanCmd)
	RegisterCmd([]string{"unban"}, "command:unban", unbanCmd)
	RegisterCmd([]string{"kick", "dkick", "roar"}, "command:(kick|dkick|roar)", kickCmd)
	RegisterCmd([]string{"kickme"}, "command:kickme", kickmeCmd)
}

func banCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	silent := cmd == "sban"
	delReply := cmd == "dban"

	userID, userObj, reason := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to ban.")
		return telegram.EndGroup
	}
	if userID == m.Client.Me().ID {
		m.Respond("❌ I cannot ban myself!")
		return telegram.EndGroup
	}
	if IsUserProtected(m.Client, m.ChatID(), userID) {
		m.Respond("❌ This user is protected (admin, approved, or elevated) and cannot be banned.")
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

	if _, err := m.Client.EditBanned(m.ChatID(), userID, &telegram.BannedOptions{Ban: true}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to ban user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}

	mention := MentionUser(userObj, userID)
	adminMention := MentionUser(m.Sender, m.SenderID())
	if !silent {
		msg := fmt.Sprintf("🔨 <b>Banned</b> %s", mention)
		if reason != "" {
			msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(reason))
		}
		m.Respond(msg)
	}
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("🔨 <b>#BAN</b>\n<b>Admin:</b> %s\n<b>User:</b> %s (<code>%d</code>)\n<b>Reason:</b> %s", adminMention, mention, userID, html.EscapeString(reason)))
	return telegram.EndGroup
}

func tbanCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, rest := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Usage: <code>/tban &lt;user&gt; &lt;1m/2h/3d&gt; [reason]</code>")
		return telegram.EndGroup
	}
	if userID == m.Client.Me().ID || IsUserProtected(m.Client, m.ChatID(), userID) {
		m.Respond("❌ Cannot temporarily ban this user.")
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
		Ban:    true,
		Rights: &telegram.ChatBannedRights{ViewMessages: true, UntilDate: until},
	}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to temp-ban user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}

	mention := MentionUser(userObj, userID)
	msg := fmt.Sprintf("⏳ <b>Temp-Banned</b> %s for <code>%s</code>", mention, parts[0])
	if reason != "" {
		msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(reason))
	}
	m.Respond(msg)
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("⏳ <b>#TBAN</b>\n<b>Admin:</b> %s\n<b>User:</b> %s (<code>%d</code>)\n<b>Duration:</b> %s\n<b>Reason:</b> %s", MentionUser(m.Sender, m.SenderID()), mention, userID, parts[0], html.EscapeString(reason)))
	return telegram.EndGroup
}

func unbanCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to unban.")
		return telegram.EndGroup
	}
	if _, err := m.Client.EditBanned(m.ChatID(), userID, &telegram.BannedOptions{Unban: true}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to unban user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	mention := MentionUser(userObj, userID)
	m.Respond(fmt.Sprintf("✅ <b>Unbanned</b> %s", mention))
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("✅ <b>#UNBAN</b>\n<b>Admin:</b> %s\n<b>User:</b> %s (<code>%d</code>)", MentionUser(m.Sender, m.SenderID()), mention, userID))
	return telegram.EndGroup
}

func kickCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	delReply := cmd == "dkick"

	userID, userObj, reason := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to kick.")
		return telegram.EndGroup
	}
	if userID == m.Client.Me().ID || IsUserProtected(m.Client, m.ChatID(), userID) {
		m.Respond("❌ Cannot kick this user.")
		return telegram.EndGroup
	}

	if delReply && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			rep.Delete()
		}
	}

	if _, err := m.Client.KickParticipant(m.ChatID(), userID); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to kick user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}

	mention := MentionUser(userObj, userID)
	msg := fmt.Sprintf("👢 <b>Kicked</b> %s", mention)
	if reason != "" {
		msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(reason))
	}
	m.Respond(msg)
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("👢 <b>#KICK</b>\n<b>Admin:</b> %s\n<b>User:</b> %s (<code>%d</code>)\n<b>Reason:</b> %s", MentionUser(m.Sender, m.SenderID()), mention, userID, html.EscapeString(reason)))
	return telegram.EndGroup
}

func kickmeCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "kickme") {
		return telegram.EndGroup
	}
	if IsUserProtected(m.Client, m.ChatID(), m.SenderID()) {
		m.Respond("Haha, I'm not kicking an admin/protected user!")
		return telegram.EndGroup
	}
	if _, err := m.Client.KickParticipant(m.ChatID(), m.SenderID()); err != nil {
		m.Respond("❌ I don't have permission to kick you.")
		return telegram.EndGroup
	}
	m.Respond("👋 Yeet! You kicked yourself out.")
	return telegram.EndGroup
}
