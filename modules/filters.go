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
		"🎯 Filters",
		"filters_help",
		"<b>🎯 Auto-Filters</b>\n\n"+
			"• <code>/filter &lt;keyword&gt; &lt;reply&gt;</code> – Add an auto-reply filter (or reply to a message)\n"+
			"• <code>/stop &lt;keyword&gt;</code> – Remove a filter\n"+
			"• <code>/filters</code> – List all active filters in the chat\n"+
			"• <code>/removeallfilters</code> – Remove all filters",
	)

	RegisterCmd([]string{"filter"}, "command:filter", addFilterCmd)
	RegisterCmd([]string{"stop"}, "command:stop", stopFilterCmd)
	RegisterCmd([]string{"filters"}, "command:filters", listFiltersCmd)
	RegisterCmd([]string{"removeallfilters"}, "command:removeallfilters", removeAllFiltersCmd)
}

func addFilterCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	args := strings.Fields(m.Text())
	if len(args) < 2 {
		m.Respond("⚠️ Usage: <code>/filter &lt;keyword&gt; &lt;reply&gt;</code>")
		return telegram.EndGroup
	}
	keyword := strings.ToLower(args[1])
	replyText := strings.TrimSpace(strings.Join(args[2:], " "))
	if replyText == "" && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			replyText = rep.Text()
		}
	}
	if replyText == "" {
		m.Respond("⚠️ Filter reply text cannot be empty.")
		return telegram.EndGroup
	}
	_ = database.SaveFilter(m.ChatID(), keyword, replyText)
	m.Respond(fmt.Sprintf("✅ Added filter for <code>%s</code>.", html.EscapeString(keyword)))
	return telegram.EndGroup
}

func stopFilterCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	kw := strings.TrimSpace(m.Args())
	if kw == "" {
		m.Respond("⚠️ Usage: <code>/stop &lt;keyword&gt;</code>")
		return telegram.EndGroup
	}
	deleted, _ := database.DeleteFilter(m.ChatID(), kw)
	if deleted {
		m.Respond(fmt.Sprintf("🗑️ Stopped filter <code>%s</code>.", html.EscapeString(kw)))
	} else {
		m.Respond("❌ Filter not found.")
	}
	return telegram.EndGroup
}

func listFiltersCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "filters") {
		return telegram.EndGroup
	}
	filters, err := database.GetChatFilters(m.ChatID())
	if err != nil || len(filters) == 0 {
		m.Respond("ℹ️ No filters active in this chat.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>🎯 Active Filters (%d):</b>\n\n", len(filters)))
	for _, f := range filters {
		sb.WriteString(fmt.Sprintf("• <code>%s</code>\n", html.EscapeString(f.Keyword)))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func removeAllFiltersCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.DeleteAllFilters(m.ChatID())
	m.Respond("🗑️ All filters in this chat have been removed.")
	return telegram.EndGroup
}

func handleChatFilters(m *telegram.NewMessage) error {
	if m.IsPrivate() || m.Text() == "" {
		return nil
	}
	filters, err := database.GetChatFilters(m.ChatID())
	if err != nil || len(filters) == 0 {
		return nil
	}
	lower := strings.ToLower(m.Text())
	words := strings.Fields(lower)
	for _, f := range filters {
		for _, w := range words {
			if w == f.Keyword {
				_, _ = m.Reply(f.Reply)
				return nil
			}
		}
	}
	return nil
}
