package modules

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"💤 AFK",
		"afk_help",
		"<b>💤 AFK (Away From Keyboard)</b>\n\n"+
			"• <code>/afk [reason]</code> or <code>brb [reason]</code> – Mark yourself as AFK\n"+
			"• When anyone replies to you or mentions your username, the bot will notify them that you're AFK.\n"+
			"• Sending any message automatically removes your AFK status.",
	)

	RegisterCmd([]string{"afk"}, "command:afk", afkCmd)
}

func afkCmd(m *telegram.NewMessage) error {
	if CheckCmdDisabled(m, "afk") {
		return telegram.EndGroup
	}
	reason := strings.TrimSpace(m.Args())
	_ = database.SetAFK(m.SenderID(), reason)
	msg := fmt.Sprintf("💤 %s is now <b>AFK</b>!", MentionUser(m.Sender, m.SenderID()))
	if reason != "" {
		msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(reason))
	}
	m.Respond(msg)
	return telegram.EndGroup
}

func handleAFKMessage(m *telegram.NewMessage) error {
	if m.Sender == nil || m.Sender.Bot {
		return nil
	}

	// Check if sender was AFK
	trimmed := strings.TrimSpace(m.Text())
	lower := strings.ToLower(trimmed)
	isBRB := lower == "brb" || strings.HasPrefix(lower, "brb ") || strings.HasPrefix(lower, "brb\n") || strings.HasPrefix(lower, "brb\t")
	if status, ok := database.GetAFK(m.SenderID()); ok {
		// Ignore if they just typed "brb"
		if !isBRB {
			_ = database.RemoveAFK(m.SenderID())
			dur := FormatDurationHuman(time.Since(status.Since))
			_, _ = m.Reply(fmt.Sprintf("👋 Welcome back %s! You were AFK for <code>%s</code>.", MentionUser(m.Sender, m.SenderID()), dur))
		}
	} else if isBRB {
		rest := strings.TrimSpace(trimmed[3:])
		_ = database.SetAFK(m.SenderID(), rest)
		msg := fmt.Sprintf("💤 %s is now <b>AFK</b>!", MentionUser(m.Sender, m.SenderID()))
		if rest != "" {
			msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(rest))
		}
		_, _ = m.Reply(msg)
		return nil
	}

	// Check if replying to an AFK user
	if m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil && rep.Sender != nil && rep.Sender.ID != m.SenderID() {
			if status, ok := database.GetAFK(rep.Sender.ID); ok {
				dur := FormatDurationHuman(time.Since(status.Since))
				msg := fmt.Sprintf("💤 %s is currently <b>AFK</b> (since <code>%s</code> ago).", MentionUser(rep.Sender, rep.Sender.ID), dur)
				if status.Reason != "" {
					msg += fmt.Sprintf("\n<b>Reason:</b> %s", html.EscapeString(status.Reason))
				}
				_, _ = m.Reply(msg)
			}
		}
	}

	return nil
}
