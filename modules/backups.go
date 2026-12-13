package modules

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

type chatBackup struct {
	Rules     string                `json:"rules"`
	Notes     []database.Note       `json:"notes"`
	Filters   []database.ChatFilter `json:"filters"`
	Blacklist []string              `json:"blacklist"`
	Locks     map[string]bool       `json:"locks"`
}

func init() {
	AddHelp(
		"💾 Backups",
		"backups_help",
		"<b>💾 Chat Backups</b>\n\n"+
			"• <code>/export</code> – Export group rules, notes, filters, blacklists & locks as JSON\n"+
			"• <code>/import</code> – Reply to an exported JSON file to restore settings",
	)

	RegisterCmd([]string{"export"}, "command:export", exportBackupCmd)
	RegisterCmd([]string{"import"}, "command:import", importBackupCmd)
}

func exportBackupCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	chatID := m.ChatID()

	noteNames, _ := database.ListNotes(chatID)
	var notes []database.Note
	for _, n := range noteNames {
		if note, ok := database.GetNote(chatID, n); ok {
			notes = append(notes, note)
		}
	}
	filters, _ := database.GetChatFilters(chatID)
	bl := database.GetBlacklist(chatID)
	locks := database.GetLocks(chatID)
	rules := database.GetRules(chatID)

	backup := chatBackup{
		Rules:     rules.Rules,
		Notes:     notes,
		Filters:   filters,
		Blacklist: bl.Words,
		Locks:     locks,
	}

	b, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		m.Respond("❌ Failed to generate backup.")
		return telegram.EndGroup
	}

	tmpPath := filepath.Join(os.TempDir(), fmt.Sprintf("backup_%d_%d.json", chatID, time.Now().Unix()))
	if err := os.WriteFile(tmpPath, b, 0644); err != nil {
		m.Respond("❌ Failed to write backup file.")
		return telegram.EndGroup
	}
	defer os.Remove(tmpPath)

	_, err = m.Client.SendMedia(chatID, tmpPath, &telegram.MediaOptions{
		Caption: fmt.Sprintf("💾 <b>Chat Backup</b> for <code>%d</code>", chatID),
	})
	if err != nil {
		m.Respond("❌ Failed to send backup file.")
	}
	return telegram.EndGroup
}

func importBackupCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a backup <code>.json</code> file with <code>/import</code>.")
		return telegram.EndGroup
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Document() == nil {
		m.Respond("❌ Replied message must be a JSON backup file.")
		return telegram.EndGroup
	}
	tmpPath := filepath.Join(os.TempDir(), fmt.Sprintf("import_%d.json", time.Now().UnixNano()))
	downloaded, err := rep.Download(&telegram.DownloadOptions{FileName: tmpPath})
	if err != nil {
		m.Respond("❌ Failed to download backup file.")
		return telegram.EndGroup
	}
	defer os.Remove(downloaded)

	b, err := os.ReadFile(downloaded)
	if err != nil {
		m.Respond("❌ Failed to read backup file.")
		return telegram.EndGroup
	}

	var backup chatBackup
	if err := json.Unmarshal(b, &backup); err != nil {
		m.Respond("❌ Invalid JSON backup format.")
		return telegram.EndGroup
	}

	chatID := m.ChatID()
	if backup.Rules != "" {
		_ = database.SetRules(chatID, backup.Rules)
	}
	for _, n := range backup.Notes {
		_ = database.SaveNote(chatID, n.Name, n.Content)
	}
	for _, f := range backup.Filters {
		_ = database.SaveFilter(chatID, f.Keyword, f.Reply)
	}
	if len(backup.Blacklist) > 0 {
		_ = database.AddBlacklistWords(chatID, backup.Blacklist)
	}
	for k, v := range backup.Locks {
		_ = database.SetLock(chatID, k, v)
	}

	m.Respond("✅ Backup imported successfully!")
	return telegram.EndGroup
}
