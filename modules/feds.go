package modules

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"🌐 Federations",
		"feds_help",
		"<b>🌐 Federations</b>\n\n"+
			"Manage global federation bans across multiple groups.\n\n"+
			"• <code>/newfed &lt;name&gt;</code> – Create a new federation\n"+
			"• <code>/delfed &lt;fed_id&gt;</code> – Delete your federation\n"+
			"• <code>/joinfed &lt;fed_id&gt;</code> – Join a federation in this group\n"+
			"• <code>/leavefed</code> – Leave the current federation\n"+
			"• <code>/chatfed</code> – View the group's current federation\n"+
			"• <code>/fedinfo [fed_id]</code> – View federation details\n"+
			"• <code>/fban &lt;user&gt; [reason]</code> – Federation-ban a user\n"+
			"• <code>/unfban &lt;user&gt;</code> – Federation-unban a user",
	)

	RegisterCmd([]string{"newfed"}, "command:newfed", newFedCmd)
	RegisterCmd([]string{"delfed"}, "command:delfed", delFedCmd)
	RegisterCmd([]string{"joinfed"}, "command:joinfed", joinFedCmd)
	RegisterCmd([]string{"leavefed"}, "command:leavefed", leaveFedCmd)
	RegisterCmd([]string{"chatfed"}, "command:chatfed", chatFedCmd)
	RegisterCmd([]string{"fedinfo"}, "command:fedinfo", fedInfoCmd)
	RegisterCmd([]string{"fban"}, "command:fban", fbanCmd)
	RegisterCmd([]string{"unfban"}, "command:unfban", unfbanCmd)
}

func randomFedID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newFedCmd(m *telegram.NewMessage) error {
	name := strings.TrimSpace(m.Args())
	if name == "" {
		m.Respond("⚠️ Usage: <code>/newfed &lt;federation name&gt;</code>")
		return telegram.EndGroup
	}
	fedID := randomFedID()
	if err := database.CreateFed(fedID, name, m.SenderID()); err != nil {
		m.Respond("❌ Failed to create federation.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🌐 Created federation <b>%s</b>!\n<b>Fed ID:</b> <code>%s</code>", html.EscapeString(name), fedID))
	return telegram.EndGroup
}

func delFedCmd(m *telegram.NewMessage) error {
	fedID := strings.TrimSpace(m.Args())
	if fedID == "" {
		m.Respond("⚠️ Usage: <code>/delfed &lt;fed_id&gt;</code>")
		return telegram.EndGroup
	}
	fed, ok := database.GetFed(fedID)
	if !ok {
		m.Respond("❌ Federation not found.")
		return telegram.EndGroup
	}
	if fed.OwnerID != m.SenderID() && !IsOwnerOrSudo(m.SenderID()) {
		m.Respond("❌ Only the federation owner can delete it.")
		return telegram.EndGroup
	}
	_ = database.DeleteFed(fedID)
	m.Respond(fmt.Sprintf("🗑️ Deleted federation <b>%s</b>.", html.EscapeString(fed.Name)))
	return telegram.EndGroup
}

func joinFedCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	fedID := strings.TrimSpace(m.Args())
	if fedID == "" {
		m.Respond("⚠️ Usage: <code>/joinfed &lt;fed_id&gt;</code>")
		return telegram.EndGroup
	}
	fed, ok := database.GetFed(fedID)
	if !ok {
		m.Respond("❌ Federation not found.")
		return telegram.EndGroup
	}
	_ = database.JoinFed(m.ChatID(), fedID)
	m.Respond(fmt.Sprintf("✅ This group has joined federation <b>%s</b> (<code>%s</code>).", html.EscapeString(fed.Name), fedID))
	return telegram.EndGroup
}

func leaveFedCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.LeaveFed(m.ChatID())
	m.Respond("✅ This group has left its federation.")
	return telegram.EndGroup
}

func chatFedCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	fedID, ok := database.GetChatFed(m.ChatID())
	if !ok {
		m.Respond("ℹ️ This chat is not part of any federation.")
		return telegram.EndGroup
	}
	fed, exists := database.GetFed(fedID)
	if !exists {
		m.Respond("ℹ️ Federation not found.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🌐 <b>Chat Federation:</b> %s\n<b>Fed ID:</b> <code>%s</code>", html.EscapeString(fed.Name), fed.FedID))
	return telegram.EndGroup
}

func fedInfoCmd(m *telegram.NewMessage) error {
	fedID := strings.TrimSpace(m.Args())
	if fedID == "" && !m.IsPrivate() {
		fedID, _ = database.GetChatFed(m.ChatID())
	}
	if fedID == "" {
		m.Respond("⚠️ Usage: <code>/fedinfo &lt;fed_id&gt;</code>")
		return telegram.EndGroup
	}
	fed, ok := database.GetFed(fedID)
	if !ok {
		m.Respond("❌ Federation not found.")
		return telegram.EndGroup
	}
	chats := database.GetFedChats(fedID)
	m.Respond(fmt.Sprintf("🌐 <b>Federation Info</b>\n\n<b>Name:</b> %s\n<b>ID:</b> <code>%s</code>\n<b>Owner:</b> <code>%d</code>\n<b>Connected Chats:</b> %d", html.EscapeString(fed.Name), fed.FedID, fed.OwnerID, len(chats)))
	return telegram.EndGroup
}

func fbanCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	fedID, ok := database.GetChatFed(m.ChatID())
	if !ok {
		m.Respond("❌ This chat is not in a federation.")
		return telegram.EndGroup
	}
	fed, exists := database.GetFed(fedID)
	if !exists || (fed.OwnerID != m.SenderID() && !IsOwnerOrSudo(m.SenderID())) {
		m.Respond("❌ Only the federation owner can fban.")
		return telegram.EndGroup
	}
	userID, userObj, reason := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username.")
		return telegram.EndGroup
	}
	if reason == "" {
		reason = "Federation Ban"
	}
	_ = database.AddFedBan(fedID, userID, m.SenderID(), reason)
	chats := database.GetFedChats(fedID)
	count := 0
	for _, cid := range chats {
		if _, err := m.Client.EditBanned(cid, userID, &telegram.BannedOptions{Ban: true}); err == nil {
			count++
		}
	}
	m.Respond(fmt.Sprintf("🌐 <b>Fed-Banned</b> %s in <b>%d</b> federation chats.\n<b>Reason:</b> %s", MentionUser(userObj, userID), count, html.EscapeString(reason)))
	return telegram.EndGroup
}

func unfbanCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	fedID, ok := database.GetChatFed(m.ChatID())
	if !ok {
		m.Respond("❌ This chat is not in a federation.")
		return telegram.EndGroup
	}
	fed, exists := database.GetFed(fedID)
	if !exists || (fed.OwnerID != m.SenderID() && !IsOwnerOrSudo(m.SenderID())) {
		m.Respond("❌ Only the federation owner can unfban.")
		return telegram.EndGroup
	}
	userID, userObj, _ := ExtractUserAndReason(m)
	if userID == 0 {
		m.Respond("⚠️ Reply to a user or provide a user ID/username.")
		return telegram.EndGroup
	}
	_ = database.RemoveFedBan(fedID, userID)
	chats := database.GetFedChats(fedID)
	count := 0
	for _, cid := range chats {
		if _, err := m.Client.EditBanned(cid, userID, &telegram.BannedOptions{Unban: true}); err == nil {
			count++
		}
	}
	m.Respond(fmt.Sprintf("✅ <b>Fed-Unbanned</b> %s in <b>%d</b> federation chats.", MentionUser(userObj, userID), count))
	return telegram.EndGroup
}
