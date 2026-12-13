package modules

import (
	"fmt"
	"html"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config/helpers"
)

func init() {
	AddHelp(
		"👮 Admins",
		"admins_help",
		"<b>👮 Admin Management</b>\n\n"+
			"• <code>/promote &lt;user&gt; [title]</code> – Promote user with standard rights\n"+
			"• <code>/fullpromote &lt;user&gt; [title]</code> – Promote with full admin rights\n"+
			"• <code>/lowpromote &lt;user&gt; [title]</code> – Promote with minimal rights\n"+
			"• <code>/demote &lt;user&gt;</code> – Demote an admin\n"+
			"• <code>/title &lt;user&gt; &lt;title&gt;</code> – Set admin custom title\n"+
			"• <code>/pin [loud/notify]</code> – Pin the replied message\n"+
			"• <code>/unpin [all]</code> – Unpin replied message (or all)\n"+
			"• <code>/invitelink</code> – Get group invite link\n"+
			"• <code>/admins</code> – List group admins\n"+
			"• <code>/bots</code> – List bots in the group\n"+
			"• <code>/zombies</code> – Clean deleted accounts from group",
	)

	RegisterCmd([]string{"promote", "fullpromote", "lowpromote"}, "command:(promote|fullpromote|lowpromote)", promoteCmd)
	RegisterCmd([]string{"demote"}, "command:demote", demoteCmd)
	RegisterCmd([]string{"title"}, "command:title", titleCmd)
	RegisterCmd([]string{"pin"}, "command:pin", pinCmd)
	RegisterCmd([]string{"unpin"}, "command:unpin", unpinCmd)
	RegisterCmd([]string{"invitelink"}, "command:invitelink", inviteLinkCmd)
	RegisterCmd([]string{"admins"}, "command:admins", adminsListCmd)
	RegisterCmd([]string{"bots"}, "command:bots", botsListCmd)
	RegisterCmd([]string{"zombies"}, "command:zombies", zombiesCmd)
}

func promoteCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	userID, userObj, title := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to promote.")
		return telegram.EndGroup
	}

	var rights *telegram.ChatAdminRights
	switch cmd {
	case "fullpromote":
		rights = &telegram.ChatAdminRights{
			ChangeInfo:     true,
			DeleteMessages: true,
			BanUsers:       true,
			InviteUsers:    true,
			PinMessages:    true,
			AddAdmins:      true,
			ManageCall:     true,
			ManageTopics:   true,
		}
	case "lowpromote":
		rights = &telegram.ChatAdminRights{
			DeleteMessages: true,
			InviteUsers:    true,
			PinMessages:    true,
		}
	default:
		rights = &telegram.ChatAdminRights{
			ChangeInfo:     true,
			DeleteMessages: true,
			BanUsers:       true,
			InviteUsers:    true,
			PinMessages:    true,
			ManageCall:     true,
		}
	}

	if _, err := m.Client.EditAdmin(m.ChatID(), userID, &telegram.AdminOptions{
		IsAdmin: true,
		Rights:  rights,
		Rank:    title,
	}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to promote user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}

	mention := MentionUser(userObj, userID)
	msg := fmt.Sprintf("👑 <b>Promoted</b> %s", mention)
	if title != "" {
		msg += fmt.Sprintf(" as <code>%s</code>", html.EscapeString(title))
	}
	m.Respond(msg)
	return telegram.EndGroup
}

func demoteCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username to demote.")
		return telegram.EndGroup
	}

	if _, err := m.Client.EditAdmin(m.ChatID(), userID, &telegram.AdminOptions{
		IsAdmin: false,
		Rights:  &telegram.ChatAdminRights{},
	}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to demote user: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("⬇️ <b>Demoted</b> %s", MentionUser(userObj, userID)))
	return telegram.EndGroup
}

func titleCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	userID, userObj, title := ExtractUserAndReason(m)
	if userID == 0 || title == "" {
		m.Respond("⚠️ Usage: <code>/title &lt;user&gt; &lt;new title&gt;</code>")
		return telegram.EndGroup
	}
	p, err := m.Client.GetChatMember(m.ChatID(), userID)
	if err != nil || p == nil || p.Rights == nil {
		m.Respond("❌ User must be an admin first.")
		return telegram.EndGroup
	}
	if _, err := m.Client.EditAdmin(m.ChatID(), userID, &telegram.AdminOptions{
		IsAdmin: true,
		Rights:  p.Rights,
		Rank:    title,
	}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to set title: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🏷️ Set title of %s to <code>%s</code>", MentionUser(userObj, userID), html.EscapeString(title)))
	return telegram.EndGroup
}

func pinCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a message to pin it.")
		return telegram.EndGroup
	}
	args := strings.ToLower(m.Args())
	silent := !(strings.Contains(args, "loud") || strings.Contains(args, "notify"))
	if _, err := m.Client.PinMessage(m.ChatID(), m.ReplyID(), &telegram.PinOptions{Silent: silent}); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to pin message: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	m.Respond("📌 Message pinned!")
	return telegram.EndGroup
}

func unpinCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	if strings.EqualFold(strings.TrimSpace(m.Args()), "all") {
		if _, err := m.Client.UnpinMessage(m.ChatID(), 0); err != nil {
			m.Respond(fmt.Sprintf("❌ Failed to unpin all: <code>%s</code>", html.EscapeString(err.Error())))
			return telegram.EndGroup
		}
		m.Respond("📌 Unpinned all messages.")
		return telegram.EndGroup
	}
	msgID := m.ReplyID()
	if msgID == 0 {
		m.Respond("⚠️ Reply to a pinned message to unpin it, or use <code>/unpin all</code>.")
		return telegram.EndGroup
	}
	if _, err := m.Client.UnpinMessage(m.ChatID(), msgID); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to unpin: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	m.Respond("📌 Message unpinned.")
	return telegram.EndGroup
}

func inviteLinkCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	link, err := m.Client.GetChatInviteLink(m.ChatID())
	if err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to get invite link: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	if exp, ok := link.(*telegram.ChatInviteExported); ok {
		m.Respond(fmt.Sprintf("🔗 <b>Invite Link:</b>\n<code>%s</code>", html.EscapeString(exp.Link)))
		return telegram.EndGroup
	}
	m.Respond("❌ Could not export invite link.")
	return telegram.EndGroup
}

func adminsListCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "admins") {
		return telegram.EndGroup
	}
	admins, err := helpers.FetchAdmins(m.Client, m.ChatID())
	if err != nil {
		m.Respond("❌ Failed to fetch admins.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString("<b>👮 Group Admins:</b>\n\n")
	for _, p := range admins {
		if p.User == nil || p.User.Deleted {
			continue
		}
		badge := "👮"
		if p.Status == "creator" {
			badge = "👑"
		}
		sb.WriteString(fmt.Sprintf("%s %s", badge, MentionUser(p.User, p.User.ID)))
		if p.Rank != "" {
			sb.WriteString(fmt.Sprintf(" — <i>%s</i>", html.EscapeString(p.Rank)))
		}
		sb.WriteString("\n")
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func botsListCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "bots") {
		return telegram.EndGroup
	}
	members, _, err := m.Client.GetChatMembers(m.ChatID(), &telegram.ParticipantOptions{
		Filter: &telegram.ChannelParticipantsBots{},
		Limit:  200,
	})
	if err != nil {
		m.Respond("❌ Failed to fetch bots.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>🤖 Bots in this chat (%d):</b>\n\n", len(members)))
	for _, p := range members {
		if p.User != nil {
			sb.WriteString(fmt.Sprintf("• %s (@%s)\n", html.EscapeString(p.User.FirstName), p.User.Username))
		}
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func zombiesCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	members, _, err := m.Client.GetChatMembers(m.ChatID(), &telegram.ParticipantOptions{Limit: 200})
	if err != nil {
		m.Respond("❌ Failed to scan members.")
		return telegram.EndGroup
	}
	removed := 0
	for _, p := range members {
		if p.User != nil && p.User.Deleted {
			if _, err := m.Client.KickParticipant(m.ChatID(), p.User.ID); err == nil {
				removed++
			}
		}
	}
	if removed == 0 {
		m.Respond("✅ No deleted accounts (zombies) found!")
	} else {
		m.Respond(fmt.Sprintf("🧹 Cleaned <b>%d</b> deleted accounts from the group.", removed))
	}
	return telegram.EndGroup
}
