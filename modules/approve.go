package modules

import (
	"fmt"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"✅ Approvals",
		"approve_help",
		"<b>✅ Approvals</b>\n\n"+
			"Approved users bypass locks, antiflood, blacklists, warns, and bans.\n\n"+
			"• <code>/approve &lt;user&gt;</code> – Approve a user\n"+
			"• <code>/unapprove &lt;user&gt;</code> – Unapprove a user\n"+
			"• <code>/approved</code> – List approved users\n"+
			"• <code>/approval &lt;user&gt;</code> – Check a user's approval status\n"+
			"• <code>/unapproveall</code> – Unapprove everyone in the chat",
	)

	RegisterCmd([]string{"approve"}, "command:approve", approveCmd)
	RegisterCmd([]string{"unapprove"}, "command:unapprove", unapproveCmd)
	RegisterCmd([]string{"approved"}, "command:approved", approvedListCmd)
	RegisterCmd([]string{"approval"}, "command:approval", approvalCheckCmd)
	RegisterCmd([]string{"unapproveall"}, "command:unapproveall", unapproveAllCmd)
}

func approveCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to approve.")
		return telegram.EndGroup
	}
	_ = database.ApproveUser(m.ChatID(), userID)
	m.Respond(fmt.Sprintf("✅ %s has been <b>approved</b> in this chat.", MentionUser(userObj, userID)))
	return telegram.EndGroup
}

func unapproveCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to unapprove.")
		return telegram.EndGroup
	}
	_ = database.UnapproveUser(m.ChatID(), userID)
	m.Respond(fmt.Sprintf("❌ %s has been <b>unapproved</b>.", MentionUser(userObj, userID)))
	return telegram.EndGroup
}

func approvedListCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "approved") {
		return telegram.EndGroup
	}
	users := database.GetApprovedUsers(m.ChatID())
	if len(users) == 0 {
		m.Respond("ℹ️ No users are approved in this chat.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>✅ Approved Users (%d):</b>\n\n", len(users)))
	for _, uid := range users {
		u, _ := m.Client.GetUser(uid)
		sb.WriteString(fmt.Sprintf("• %s (<code>%d</code>)\n", MentionUser(u, uid), uid))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func approvalCheckCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		userID = m.SenderID()
		userObj = m.Sender
	}
	if database.IsUserApproved(m.ChatID(), userID) {
		m.Respond(fmt.Sprintf("✅ %s is <b>approved</b>.", MentionUser(userObj, userID)))
	} else {
		m.Respond(fmt.Sprintf("❌ %s is <b>not</b> approved.", MentionUser(userObj, userID)))
	}
	return telegram.EndGroup
}

func unapproveAllCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.UnapproveAll(m.ChatID())
	m.Respond("✅ All approved users in this chat have been unapproved.")
	return telegram.EndGroup
}
