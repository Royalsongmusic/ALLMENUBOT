package modules

import (
	"fmt"
	"html"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config/helpers"
	"main/database"
)

func init() {
	AddHelp(
		"🚨 Reports",
		"reports_help",
		"<b>🚨 Reporting</b>\n\n"+
			"• <code>/report [reason]</code> or <code>@admin</code> (reply to a message) – Report a message to group admins\n"+
			"• <code>/reports &lt;on/off&gt;</code> – Enable or disable reporting in the chat",
	)

	RegisterCmd([]string{"report"}, "command:report", reportCmd)
	RegisterCmd([]string{"reports"}, "command:reports", reportsToggleCmd)
}

func reportCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "report") {
		return telegram.EndGroup
	}
	if !database.AreReportsEnabled(m.ChatID()) {
		return telegram.EndGroup
	}
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a message with <code>/report</code> or <code>@admin</code> to report it.")
		return telegram.EndGroup
	}
	reply, err := m.GetReplyMessage()
	if err != nil || reply == nil || reply.Sender == nil {
		return telegram.EndGroup
	}
	if isAdm, err := helpers.IsChatAdmin(m.Client, m.ChatID(), reply.Sender.ID); err == nil && isAdm {
		m.Respond("❌ You cannot report an admin.")
		return telegram.EndGroup
	}

	admins, err := helpers.GetAdmins(m.Client, m.ChatID())
	if err != nil {
		return telegram.EndGroup
	}

	var mentions []string
	for _, id := range admins {
		mentions = append(mentions, fmt.Sprintf("<a href=\"tg://user?id=%d\">\u200b</a>", id))
	}

	reason := strings.TrimSpace(m.Args())
	msg := fmt.Sprintf("🚨 <b>Reported</b> %s to admins!%s", MentionUser(reply.Sender, reply.Sender.ID), strings.Join(mentions, ""))
	if reason != "" {
		msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(reason))
	}
	m.Respond(msg)
	SendChatLog(m.Client, m.ChatID(), fmt.Sprintf("🚨 <b>#REPORT</b>\n<b>Reporter:</b> %s\n<b>Reported:</b> %s\n<b>Reason:</b> %s", MentionUser(m.Sender, m.SenderID()), MentionUser(reply.Sender, reply.Sender.ID), html.EscapeString(reason)))
	return telegram.EndGroup
}

func reportsToggleCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "on", "yes":
		_ = database.SetReportsEnabled(m.ChatID(), true)
		m.Respond("✅ Reporting is now <b>enabled</b>.")
	case "off", "no":
		_ = database.SetReportsEnabled(m.ChatID(), false)
		m.Respond("❌ Reporting is now <b>disabled</b>.")
	default:
		status := "disabled"
		if database.AreReportsEnabled(m.ChatID()) {
			status = "enabled"
		}
		m.Respond(fmt.Sprintf("ℹ️ Reports are currently <b>%s</b>.\nUse <code>/reports on</code> or <code>/reports off</code>.", status))
	}
	return telegram.EndGroup
}

func handleAtAdminReport(m *telegram.NewMessage) error {
	if m.IsPrivate() {
		return nil
	}
	lower := strings.ToLower(m.Text())
	if strings.Contains(lower, "@admin") || strings.Contains(lower, "@admins") {
		if m.IsReply() {
			return reportCmd(m)
		}
	}
	return nil
}
