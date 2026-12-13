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
		"📝 Notes",
		"notes_help",
		"<b>📝 Notes</b>\n\n"+
			"• <code>/save &lt;name&gt; &lt;content&gt;</code> – Save a note (or reply to a message)\n"+
			"• <code>/get &lt;name&gt;</code> or <code>#name</code> – Retrieve a note\n"+
			"• <code>/notes</code> – List all saved notes in this chat\n"+
			"• <code>/clear &lt;name&gt;</code> – Delete a note\n"+
			"• <code>/removeallnotes</code> – Delete all notes in this chat",
	)

	RegisterCmd([]string{"save"}, "command:save", saveNoteCmd)
	RegisterCmd([]string{"get"}, "command:get", getNoteCmd)
	RegisterCmd([]string{"notes"}, "command:notes", listNotesCmd)
	RegisterCmd([]string{"clear"}, "command:clear", clearNoteCmd)
	RegisterCmd([]string{"removeallnotes"}, "command:removeallnotes", removeAllNotesCmd)
}

func saveNoteCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	args := strings.Fields(m.Text())
	if len(args) < 2 {
		m.Respond("⚠️ Usage: <code>/save &lt;name&gt; &lt;content&gt;</code> (or reply to a message)")
		return telegram.EndGroup
	}
	name := strings.TrimPrefix(args[1], "#")
	content := strings.TrimSpace(strings.Join(args[2:], " "))
	if content == "" && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			content = rep.Text()
		}
	}
	if content == "" {
		m.Respond("⚠️ Note content cannot be empty.")
		return telegram.EndGroup
	}
	_ = database.SaveNote(m.ChatID(), name, content)
	m.Respond(fmt.Sprintf("✅ Saved note <code>%s</code>.", html.EscapeString(strings.ToLower(name))))
	return telegram.EndGroup
}

func getNoteCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "get") {
		return telegram.EndGroup
	}
	name := strings.TrimPrefix(strings.TrimSpace(m.Args()), "#")
	if name == "" {
		m.Respond("⚠️ Usage: <code>/get &lt;name&gt;</code>")
		return telegram.EndGroup
	}
	note, ok := database.GetNote(m.ChatID(), name)
	if !ok {
		m.Respond("❌ Note not found.")
		return telegram.EndGroup
	}
	m.Respond(note.Content)
	return telegram.EndGroup
}

func listNotesCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "notes") {
		return telegram.EndGroup
	}
	names, err := database.ListNotes(m.ChatID())
	if err != nil || len(names) == 0 {
		m.Respond("ℹ️ No notes saved in this chat.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>📝 Notes in this chat (%d):</b>\n\n", len(names)))
	for _, n := range names {
		sb.WriteString(fmt.Sprintf("• <code>#%s</code>\n", html.EscapeString(n)))
	}
	sb.WriteString("\n<i>Use /get &lt;name&gt; or #name to retrieve a note.</i>")
	m.Respond(sb.String())
	return telegram.EndGroup
}

func clearNoteCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	name := strings.TrimPrefix(strings.TrimSpace(m.Args()), "#")
	if name == "" {
		m.Respond("⚠️ Usage: <code>/clear &lt;name&gt;</code>")
		return telegram.EndGroup
	}
	deleted, _ := database.DeleteNote(m.ChatID(), name)
	if deleted {
		m.Respond(fmt.Sprintf("🗑️ Deleted note <code>%s</code>.", html.EscapeString(name)))
	} else {
		m.Respond("❌ Note not found.")
	}
	return telegram.EndGroup
}

func removeAllNotesCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.DeleteAllNotes(m.ChatID())
	m.Respond("🗑️ All notes in this chat have been deleted.")
	return telegram.EndGroup
}

func handleHashNoteTrigger(m *telegram.NewMessage) error {
	if m.IsPrivate() {
		return nil
	}
	text := strings.TrimSpace(m.Text())
	if !strings.HasPrefix(text, "#") || len(text) < 2 {
		return nil
	}
	fields := strings.Fields(text)
	name := strings.TrimPrefix(fields[0], "#")
	if note, ok := database.GetNote(m.ChatID(), name); ok {
		_, _ = m.Reply(note.Content)
	}
	return nil
}
