package modules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/database"
)

func init() {
	AddHelp(
		"👑 Disasters",
		"disasters_help",
		"<b>👑 Elevated Users (Disasters)</b>\n\n"+
			"• <code>/addsudo</code>, <code>/removesudo</code> – Manage Sudo users (Owner only)\n"+
			"• <code>/addsupport</code>, <code>/removesupport</code> – Manage Support users\n"+
			"• <code>/addwhitelist</code>, <code>/removewhitelist</code> – Manage Whitelist users\n"+
			"• <code>/addtiger</code>, <code>/removetiger</code> – Manage Tiger users\n"+
			"• <code>/sudolist</code>, <code>/supportlist</code>, <code>/whitelistlist</code>, <code>/tigers</code>, <code>/devlist</code> – View lists",
	)

	RegisterCmd([]string{"addsudo", "addsupport", "addwhitelist", "addtiger"}, "command:(addsudo|addsupport|addwhitelist|addtiger)", addDisasterCmd)
	RegisterCmd([]string{"removesudo", "removesupport", "removewhitelist", "removetiger"}, "command:(removesudo|removesupport|removewhitelist|removetiger)", removeDisasterCmd)
	RegisterCmd([]string{"sudolist", "supportlist", "whitelistlist", "tigers", "devlist"}, "command:(sudolist|supportlist|whitelistlist|tigers|devlist)", listDisastersCmd)
}

func addDisasterCmd(m *telegram.NewMessage) error {
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	role := strings.TrimPrefix(cmd, "add")

	if role == "sudo" && !slices.Contains(config.OwnerId, m.SenderID()) {
		m.Respond("❌ Only Bot Owners can add Sudo users.")
		return telegram.EndGroup
	}
	if role != "sudo" && !IsOwnerOrSudo(m.SenderID()) {
		m.Respond("❌ Only Bot Owners or Sudo users can use this command.")
		return telegram.EndGroup
	}

	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username.")
		return telegram.EndGroup
	}
	_ = database.SetElevatedRole(userID, role)
	m.Respond(fmt.Sprintf("👑 Added %s to <b>%s</b> list.", MentionUser(userObj, userID), role))
	return telegram.EndGroup
}

func removeDisasterCmd(m *telegram.NewMessage) error {
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	role := strings.TrimPrefix(cmd, "remove")

	if role == "sudo" && !slices.Contains(config.OwnerId, m.SenderID()) {
		m.Respond("❌ Only Bot Owners can remove Sudo users.")
		return telegram.EndGroup
	}
	if role != "sudo" && !IsOwnerOrSudo(m.SenderID()) {
		m.Respond("❌ Only Bot Owners or Sudo users can use this command.")
		return telegram.EndGroup
	}

	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username.")
		return telegram.EndGroup
	}
	_ = database.RemoveElevatedRole(userID)
	m.Respond(fmt.Sprintf("🗑️ Removed %s from <b>%s</b> list.", MentionUser(userObj, userID), role))
	return telegram.EndGroup
}

func listDisastersCmd(m *telegram.NewMessage) error {
	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	var sb strings.Builder

	formatList := func(title string, ids []int64) {
		sb.WriteString(fmt.Sprintf("<b>%s:</b>\n", title))
		if len(ids) == 0 {
			sb.WriteString("• <i>None</i>\n\n")
			return
		}
		for _, id := range ids {
			u, _ := m.Client.GetUser(id)
			sb.WriteString(fmt.Sprintf("• %s (<code>%d</code>)\n", MentionUser(u, id), id))
		}
		sb.WriteString("\n")
	}

	switch cmd {
	case "sudolist":
		formatList("⚡ Sudo Users", database.ListElevatedByRole("sudo"))
	case "supportlist":
		formatList("🛡️ Support Users", database.ListElevatedByRole("support"))
	case "whitelistlist":
		formatList("⚪ Whitelist Users", database.ListElevatedByRole("whitelist"))
	case "tigers":
		formatList("🐯 Tiger Users", database.ListElevatedByRole("tiger"))
	default:
		formatList("👑 Bot Owners", config.OwnerId)
		formatList("⚡ Sudo Users", database.ListElevatedByRole("sudo"))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}
