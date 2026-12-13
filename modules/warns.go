package modules

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"⚠️ Warns",
		"warns_help",
		"<b>⚠️ Warnings</b>\n\n"+
			"• <code>/warn &lt;user&gt; [reason]</code> – Warn a user\n"+
			"• <code>/dwarn &lt;user&gt; [reason]</code> – Delete replied message & warn\n"+
			"• <code>/swarn &lt;user&gt; [reason]</code> – Silently warn a user\n"+
			"• <code>/warns &lt;user&gt;</code> – Check user's warnings\n"+
			"• <code>/resetwarn &lt;user&gt;</code> – Clear user's warnings\n"+
			"• <code>/resetallwarns</code> – Clear all warnings in the chat\n"+
			"• <code>/warnlimit &lt;num&gt;</code> – Set max warns before action\n"+
			"• <code>/strongwarn &lt;on/off&gt;</code> – On = ban at limit, Off = kick at limit",
	)

	RegisterCmd([]string{"warn", "dwarn", "swarn"}, "command:(warn|dwarn|swarn)", warnCmd)
	RegisterCmd([]string{"warns"}, "command:warns", warnsListCmd)
	RegisterCmd([]string{"resetwarn"}, "command:resetwarn", resetWarnCmd)
	RegisterCmd([]string{"resetallwarns"}, "command:resetallwarns", resetAllWarnsCmd)
	RegisterCmd([]string{"warnlimit"}, "command:warnlimit", warnLimitCmd)
	RegisterCmd([]string{"strongwarn"}, "command:strongwarn", strongWarnCmd)
}

func warnCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	silent := cmd == "swarn"
	delReply := cmd == "dwarn"

	userID, userObj, reason := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to warn.")
		return telegram.EndGroup
	}
	if userID == m.Client.Me().ID || IsUserProtected(m.Client, m.ChatID(), userID) {
		m.Respond("❌ Cannot warn this user.")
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

	count, _, err := database.AddWarn(m.ChatID(), userID, reason)
	if err != nil {
		m.Respond("❌ Failed to record warning.")
		return telegram.EndGroup
	}

	ws := database.GetWarnSettings(m.ChatID())
	mention := MentionUser(userObj, userID)

	if count >= ws.Limit {
		_ = database.ResetWarns(m.ChatID(), userID)
		if ws.SoftWarn {
			_, _ = m.Client.KickParticipant(m.ChatID(), userID)
			m.Respond(fmt.Sprintf("⚠️ %s reached <b>%d/%d</b> warnings and has been <b>kicked</b>!", mention, count, ws.Limit))
		} else {
			_, _ = m.Client.EditBanned(m.ChatID(), userID, &telegram.BannedOptions{Ban: true})
			m.Respond(fmt.Sprintf("⚠️ %s reached <b>%d/%d</b> warnings and has been <b>banned</b>!", mention, count, ws.Limit))
		}
		return telegram.EndGroup
	}

	if !silent {
		msg := fmt.Sprintf("⚠️ %s has <b>%d/%d</b> warnings!", mention, count, ws.Limit)
		if reason != "" {
			msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(reason))
		}
		m.Respond(msg)
	}
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("⚠️ <b>#WARN</b> (%d/%d)\n<b>Admin:</b> %s\n<b>User:</b> %s (<code>%d</code>)\n<b>Reason:</b> %s", count, ws.Limit, MentionUser(m.Sender, m.SenderID()), mention, userID, html.EscapeString(reason)))
	return telegram.EndGroup
}

func warnsListCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "warns") {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		userID = m.SenderID()
		userObj = m.Sender
	}
	reasons := database.GetWarns(m.ChatID(), userID)
	ws := database.GetWarnSettings(m.ChatID())
	mention := MentionUser(userObj, userID)

	if len(reasons) == 0 {
		m.Respond(fmt.Sprintf("✅ %s has no warnings (0/%d).", mention, ws.Limit))
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("⚠️ <b>Warnings for %s (%d/%d):</b>\n\n", mention, len(reasons), ws.Limit))
	for i, r := range reasons {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, html.EscapeString(r)))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func resetWarnCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username.")
		return telegram.EndGroup
	}
	_ = database.ResetWarns(m.ChatID(), userID)
	m.Respond(fmt.Sprintf("✅ Warnings reset for %s.", MentionUser(userObj, userID)))
	return telegram.EndGroup
}

func resetAllWarnsCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.ResetAllChatWarns(m.ChatID())
	m.Respond("✅ All warnings in this chat have been cleared.")
	return telegram.EndGroup
}

func warnLimitCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.TrimSpace(m.Args())
	if arg == "" {
		ws := database.GetWarnSettings(m.ChatID())
		m.Respond(fmt.Sprintf("ℹ️ Current warn limit is <b>%d</b>.", ws.Limit))
		return telegram.EndGroup
	}
	n, err := strconv.Atoi(arg)
	if err != nil || n < 1 || n > 50 {
		m.Respond("❌ Please provide a valid number between 1 and 50.")
		return telegram.EndGroup
	}
	_ = database.SetWarnLimit(m.ChatID(), n)
	m.Respond(fmt.Sprintf("✅ Warn limit updated to <b>%d</b>.", n))
	return telegram.EndGroup
}

func strongWarnCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "on", "yes", "true":
		_ = database.SetWarnStrength(m.ChatID(), false)
		m.Respond("✅ Strong warn enabled: users exceeding warn limit will be <b>banned</b>.")
	case "off", "no", "false":
		_ = database.SetWarnStrength(m.ChatID(), true)
		m.Respond("✅ Strong warn disabled: users exceeding warn limit will be <b>kicked</b>.")
	default:
		m.Respond("⚠️ Usage: <code>/strongwarn on</code> or <code>/strongwarn off</code>")
	}
	return telegram.EndGroup
}
