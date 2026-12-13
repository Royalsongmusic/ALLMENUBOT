package modules

import (
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

func init() {
	AddHelp(
		"🎭 BL Stickers",
		"blstickers_help",
		"<b>🎭 Blacklist Stickers</b>\n\n"+
			"• <code>/addblsticker</code> – Reply to a sticker to blacklist it\n"+
			"• <code>/unblsticker</code> – Reply to a sticker to unblacklist it\n"+
			"• <code>/blsticker</code> – List blacklisted sticker IDs\n"+
			"• <code>/blstickermode &lt;delete/warn/ban/mute/kick&gt;</code> – Set action mode",
	)

	RegisterCmd([]string{"addblsticker"}, "command:addblsticker", addBLStickerCmd)
	RegisterCmd([]string{"unblsticker"}, "command:unblsticker", unBLStickerCmd)
	RegisterCmd([]string{"blsticker"}, "command:blsticker", listBLStickersCmd)
	RegisterCmd([]string{"blstickermode"}, "command:blstickermode", blStickerModeCmd)
}

func addBLStickerCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a sticker to blacklist it.")
		return telegram.EndGroup
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Sticker() == nil {
		m.Respond("❌ That message is not a sticker.")
		return telegram.EndGroup
	}
	id := strconv.FormatInt(rep.Sticker().ID, 10)
	_ = database.AddBLSticker(m.ChatID(), id)
	m.Respond(fmt.Sprintf("✅ Blacklisted sticker <code>%s</code>.", id))
	return telegram.EndGroup
}

func unBLStickerCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a sticker to unblacklist it.")
		return telegram.EndGroup
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Sticker() == nil {
		m.Respond("❌ That message is not a sticker.")
		return telegram.EndGroup
	}
	id := strconv.FormatInt(rep.Sticker().ID, 10)
	_ = database.RemoveBLSticker(m.ChatID(), id)
	m.Respond(fmt.Sprintf("✅ Unblacklisted sticker <code>%s</code>.", id))
	return telegram.EndGroup
}

func listBLStickersCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "blsticker") {
		return telegram.EndGroup
	}
	cfg := database.GetBLStickers(m.ChatID())
	if len(cfg.Stickers) == 0 {
		m.Respond("ℹ️ No blacklisted stickers in this chat.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>🎭 Blacklisted Stickers (mode: %s):</b>\n\n", cfg.Mode))
	for _, s := range cfg.Stickers {
		sb.WriteString(fmt.Sprintf("• <code>%s</code>\n", html.EscapeString(s)))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func blStickerModeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	mode := strings.ToLower(strings.TrimSpace(m.Args()))
	switch mode {
	case "delete", "warn", "ban", "mute", "kick":
		_ = database.SetBLStickerMode(m.ChatID(), mode)
		m.Respond(fmt.Sprintf("✅ Blacklist sticker mode set to <b>%s</b>.", mode))
	default:
		m.Respond("⚠️ Valid modes: <code>delete</code>, <code>warn</code>, <code>ban</code>, <code>mute</code>, <code>kick</code>")
	}
	return telegram.EndGroup
}

func handleBlacklistSticker(m *telegram.NewMessage) error {
	if m.IsPrivate() || m.Sticker() == nil {
		return nil
	}
	if IsUserProtected(m.Client, m.ChatID(), m.SenderID()) {
		return nil
	}
	cfg := database.GetBLStickers(m.ChatID())
	if len(cfg.Stickers) == 0 {
		return nil
	}
	id := strconv.FormatInt(m.Sticker().ID, 10)
	if !slices.Contains(cfg.Stickers, id) {
		return nil
	}

	_, _ = m.Delete()
	switch cfg.Mode {
	case "ban":
		_, _ = m.Client.EditBanned(m.ChatID(), m.SenderID(), &telegram.BannedOptions{Ban: true})
	case "mute":
		_, _ = m.Client.EditBanned(m.ChatID(), m.SenderID(), &telegram.BannedOptions{Mute: true})
	case "kick":
		_, _ = m.Client.KickParticipant(m.ChatID(), m.SenderID())
	case "warn":
		_, _, _ = database.AddWarn(m.ChatID(), m.SenderID(), "Blacklisted sticker")
	}
	return telegram.EndGroup
}
