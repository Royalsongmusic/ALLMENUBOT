package modules

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

var validLockTypes = []string{
	"all", "text", "media", "photo", "video", "audio", "voice",
	"document", "sticker", "gif", "url", "forward", "bots",
}

func init() {
	AddHelp(
		"🔒 Locks",
		"locks_help",
		"<b>🔒 Chat Locks</b>\n\n"+
			"Restrict specific message types in your group.\n\n"+
			"• <code>/lock &lt;type&gt;</code> – Lock a message type\n"+
			"• <code>/unlock &lt;type&gt;</code> – Unlock a message type\n"+
			"• <code>/locks</code> – View currently locked types\n"+
			"• <code>/locktypes</code> – List all available lock types",
	)

	RegisterCmd([]string{"lock"}, "command:lock", lockCmd)
	RegisterCmd([]string{"unlock"}, "command:unlock", unlockCmd)
	RegisterCmd([]string{"locks"}, "command:locks", locksListCmd)
	RegisterCmd([]string{"locktypes"}, "command:locktypes", lockTypesCmd)
}

func lockTypesCmd(m *telegram.NewMessage) error {
	m.Respond("<b>🔒 Available Lock Types:</b>\n<code>" + strings.Join(validLockTypes, "</code>, <code>") + "</code>")
	return telegram.EndGroup
}

func lockCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	args := strings.Fields(strings.ToLower(m.Args()))
	if len(args) == 0 {
		m.Respond("⚠️ Usage: <code>/lock &lt;type&gt;</code> (see <code>/locktypes</code>)")
		return telegram.EndGroup
	}
	var locked []string
	for _, t := range args {
		if slices.Contains(validLockTypes, t) {
			_ = database.SetLock(m.ChatID(), t, true)
			locked = append(locked, t)
		}
	}
	if len(locked) == 0 {
		m.Respond("❌ No valid lock types provided. See <code>/locktypes</code>.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🔒 Locked: <code>%s</code>", strings.Join(locked, "</code>, <code>")))
	return telegram.EndGroup
}

func unlockCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	args := strings.Fields(strings.ToLower(m.Args()))
	if len(args) == 0 {
		m.Respond("⚠️ Usage: <code>/unlock &lt;type&gt;</code>")
		return telegram.EndGroup
	}
	var unlocked []string
	for _, t := range args {
		if slices.Contains(validLockTypes, t) {
			_ = database.SetLock(m.ChatID(), t, false)
			unlocked = append(unlocked, t)
		}
	}
	if len(unlocked) == 0 {
		m.Respond("❌ No valid lock types provided.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🔓 Unlocked: <code>%s</code>", strings.Join(unlocked, "</code>, <code>")))
	return telegram.EndGroup
}

func locksListCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "locks") {
		return telegram.EndGroup
	}
	locks := database.GetLocks(m.ChatID())
	var active []string
	for k, v := range locks {
		if v {
			active = append(active, k)
		}
	}
	sort.Strings(active)
	if len(active) == 0 {
		m.Respond("🔓 No locks are currently active in this chat.")
		return telegram.EndGroup
	}
	m.Respond("<b>🔒 Active Locks:</b>\n<code>" + strings.Join(active, "</code>, <code>") + "</code>")
	return telegram.EndGroup
}

func handleChatLocks(m *telegram.NewMessage) error {
	if m.IsPrivate() {
		return nil
	}
	locks := database.GetLocks(m.ChatID())
	if len(locks) == 0 {
		return nil
	}
	if IsUserProtected(m.Client, m.ChatID(), m.SenderID()) {
		return nil
	}

	shouldDelete := false
	switch {
	case locks["all"]:
		shouldDelete = true
	case locks["forward"] && m.IsForward():
		shouldDelete = true
	case locks["media"] && m.IsMedia():
		shouldDelete = true
	case locks["photo"] && m.Photo() != nil:
		shouldDelete = true
	case locks["video"] && m.Video() != nil:
		shouldDelete = true
	case locks["audio"] && m.Audio() != nil:
		shouldDelete = true
	case locks["voice"] && m.Voice() != nil:
		shouldDelete = true
	case locks["document"] && m.Document() != nil:
		shouldDelete = true
	case locks["sticker"] && m.Sticker() != nil:
		shouldDelete = true
	case locks["gif"] && m.Animation() != nil:
		shouldDelete = true
	case locks["text"] && !m.IsMedia() && m.Text() != "":
		shouldDelete = true
	case locks["url"] && (strings.Contains(strings.ToLower(m.Text()), "http://") || strings.Contains(strings.ToLower(m.Text()), "https://") || strings.Contains(strings.ToLower(m.Text()), "t.me/")):
		shouldDelete = true
	}

	if shouldDelete {
		_, _ = m.Delete()
		return telegram.EndGroup
	}
	return nil
}
