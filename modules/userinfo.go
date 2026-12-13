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
		"ℹ️ User Info",
		"userinfo_help",
		"<b>ℹ️ User Info & IDs</b>\n\n"+
			"• <code>/id</code> – Get your ID, chat ID, and replied user's ID\n"+
			"• <code>/gifid</code> – Get file ID of a replied GIF/animation\n"+
			"• <code>/info [user]</code> – Get detailed info about a user\n"+
			"• <code>/setbio &lt;text&gt;</code> – Set a user's bio (reply to them)\n"+
			"• <code>/bio [user]</code> – View a user's bio\n"+
			"• <code>/setme &lt;text&gt;</code> – Set your own about-me\n"+
			"• <code>/me [user]</code> – View your or another user's about-me",
	)

	RegisterCmd([]string{"id"}, "command:id", idCmd)
	RegisterCmd([]string{"gifid"}, "command:gifid", gifIDCmd)
	RegisterCmd([]string{"info"}, "command:info", infoCmd)
	RegisterCmd([]string{"setbio"}, "command:setbio", setBioCmd)
	RegisterCmd([]string{"bio"}, "command:bio", bioCmd)
	RegisterCmd([]string{"setme"}, "command:setme", setMeCmd)
	RegisterCmd([]string{"me"}, "command:me", meCmd)
}

func idCmd(m *telegram.NewMessage) error {
	if CheckCmdDisabled(m, "id") {
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>💬 Chat ID:</b> <code>%d</code>\n", m.ChatID()))
	sb.WriteString(fmt.Sprintf("<b>👤 Your ID:</b> <code>%d</code>\n", m.SenderID()))
	if m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil && rep.Sender != nil {
			sb.WriteString(fmt.Sprintf("<b>↩️ Replied User ID:</b> <code>%d</code>\n", rep.Sender.ID))
		}
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func gifIDCmd(m *telegram.NewMessage) error {
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a GIF/animation to get its ID.")
		return telegram.EndGroup
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Animation() == nil {
		m.Respond("❌ That's not a GIF/animation.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🎞️ <b>GIF ID:</b> <code>%d</code>", rep.Animation().ID))
	return telegram.EndGroup
}

func infoCmd(m *telegram.NewMessage) error {
	if CheckCmdDisabled(m, "info") {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		userID = m.SenderID()
		userObj = m.Sender
	}
	if userObj == nil {
		userObj, _ = m.Client.GetUser(userID)
	}

	var sb strings.Builder
	sb.WriteString("<b>👤 User Information</b>\n\n")
	sb.WriteString(fmt.Sprintf("<b>🆔 ID:</b> <code>%d</code>\n", userID))
	if userObj != nil {
		sb.WriteString(fmt.Sprintf("<b>📛 First Name:</b> %s\n", html.EscapeString(userObj.FirstName)))
		if userObj.LastName != "" {
			sb.WriteString(fmt.Sprintf("<b>📛 Last Name:</b> %s\n", html.EscapeString(userObj.LastName)))
		}
		if userObj.Username != "" {
			sb.WriteString(fmt.Sprintf("<b>🔗 Username:</b> @%s\n", userObj.Username))
		}
		sb.WriteString(fmt.Sprintf("<b>🤖 Bot:</b> %v\n", userObj.Bot))
	}
	if role := database.GetElevatedRole(userID); role != "" {
		sb.WriteString(fmt.Sprintf("<b>👑 Disaster Level:</b> <code>%s</code>\n", role))
	}
	if _, gbanned := database.GetGBan(userID); gbanned {
		sb.WriteString("<b>🌐 Globally Banned:</b> Yes\n")
	}
	prof := database.GetUserProfile(userID)
	if prof.About != "" {
		sb.WriteString(fmt.Sprintf("<b>📝 About:</b> %s\n", html.EscapeString(prof.About)))
	}
	if prof.Bio != "" {
		sb.WriteString(fmt.Sprintf("<b>💬 Bio:</b> %s\n", html.EscapeString(prof.Bio)))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func setBioCmd(m *telegram.NewMessage) error {
	if !m.IsReply() {
		m.Respond("⚠️ Reply to someone's message with <code>/setbio &lt;text&gt;</code>.")
		return telegram.EndGroup
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Sender == nil {
		return telegram.EndGroup
	}
	if rep.Sender.ID == m.SenderID() {
		m.Respond("❌ You can't set your own bio! Use <code>/setme</code> instead.")
		return telegram.EndGroup
	}
	bio := strings.TrimSpace(m.Args())
	if bio == "" {
		m.Respond("⚠️ Bio text cannot be empty.")
		return telegram.EndGroup
	}
	_ = database.SetUserBio(rep.Sender.ID, bio)
	m.Respond(fmt.Sprintf("✅ Updated bio for %s.", MentionUser(rep.Sender, rep.Sender.ID)))
	return telegram.EndGroup
}

func bioCmd(m *telegram.NewMessage) error {
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		userID = m.SenderID()
		userObj = m.Sender
	}
	prof := database.GetUserProfile(userID)
	if prof.Bio == "" {
		m.Respond(fmt.Sprintf("ℹ️ %s doesn't have a bio set yet.", MentionUser(userObj, userID)))
	} else {
		m.Respond(fmt.Sprintf("<b>💬 %s's Bio:</b>\n%s", MentionUser(userObj, userID), html.EscapeString(prof.Bio)))
	}
	return telegram.EndGroup
}

func setMeCmd(m *telegram.NewMessage) error {
	about := strings.TrimSpace(m.Args())
	if about == "" {
		m.Respond("⚠️ Usage: <code>/setme &lt;text&gt;</code>")
		return telegram.EndGroup
	}
	_ = database.SetUserAbout(m.SenderID(), about)
	m.Respond("✅ Your about-me info has been updated!")
	return telegram.EndGroup
}

func meCmd(m *telegram.NewMessage) error {
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		userID = m.SenderID()
		userObj = m.Sender
	}
	prof := database.GetUserProfile(userID)
	if prof.About == "" {
		m.Respond(fmt.Sprintf("ℹ️ %s hasn't set an about-me yet.", MentionUser(userObj, userID)))
	} else {
		m.Respond(fmt.Sprintf("<b>📝 About %s:</b>\n%s", MentionUser(userObj, userID), html.EscapeString(prof.About)))
	}
	return telegram.EndGroup
}
