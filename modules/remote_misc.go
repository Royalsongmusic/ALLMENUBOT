package modules

import (
	"fmt"
	"html"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/config/helpers"
)

func init() {
	AddHelp(
		"🛰️ Remote & Style",
		"remote_style_help",
		"<b>🛰️ Remote Moderation, Alive & Style</b>\n\n"+
			"• <code>/rban &lt;chat_id&gt; &lt;user&gt;</code> – Remote ban\n"+
			"• <code>/runban &lt;chat_id&gt; &lt;user&gt;</code> – Remote unban\n"+
			"• <code>/rmute &lt;chat_id&gt; &lt;user&gt;</code> – Remote mute\n"+
			"• <code>/runmute &lt;chat_id&gt; &lt;user&gt;</code> – Remote unmute\n"+
			"• <code>/rpunch &lt;chat_id&gt; &lt;user&gt;</code> – Remote kick\n"+
			"• <code>/alive</code> – Check bot alive status & uptime\n"+
			"• <code>/repo</code> – Bot source info\n"+
			"• <code>/style &lt;text&gt;</code> – Convert text to fancy Unicode fonts\n"+
			"• <code>/banall</code> – Ban all non-admin members (Owner only)",
	)

	RegisterCmd([]string{"rban", "runban", "rmute", "runmute", "rpunch"}, "command:(rban|runban|rmute|runmute|rpunch)", remoteModCmd)
	RegisterCmd([]string{"alive"}, "command:alive", aliveCmd)
	RegisterCmd([]string{"repo"}, "command:repo", repoCmd)
	RegisterCmd([]string{"style", "font"}, "command:(style|font)", styleCmd)
	RegisterCmd([]string{"banall"}, "command:banall", banAllCmd)
}

func remoteModCmd(m *telegram.NewMessage) error {
	if !IsOwnerOrSudo(m.SenderID()) {
		m.Respond("❌ Only Bot Owners or Sudo users can use remote commands.")
		return telegram.EndGroup
	}
	args := strings.Fields(m.Args())
	if len(args) < 2 {
		m.Respond("⚠️ Usage: <code>/rban &lt;chat_id&gt; &lt;user_id/@username&gt;</code>")
		return telegram.EndGroup
	}
	chatID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		m.Respond("❌ Invalid chat ID.")
		return telegram.EndGroup
	}
	var userID int64
	if id, err := strconv.ParseInt(args[1], 10, 64); err == nil {
		userID = id
	} else {
		uname := strings.TrimPrefix(args[1], "@")
		if res, err := m.Client.ResolveUsername(uname); err == nil {
			if u, ok := res.(*telegram.UserObj); ok && u != nil {
				userID = u.ID
			}
		}
	}
	if userID == 0 {
		m.Respond("❌ Could not resolve target user.")
		return telegram.EndGroup
	}

	cmd := strings.ToLower(strings.TrimPrefix(m.GetCommand(), "/"))
	switch cmd {
	case "rban":
		_, err = m.Client.EditBanned(chatID, userID, &telegram.BannedOptions{Ban: true})
	case "runban":
		_, err = m.Client.EditBanned(chatID, userID, &telegram.BannedOptions{Unban: true})
	case "rmute":
		_, err = m.Client.EditBanned(chatID, userID, &telegram.BannedOptions{Mute: true})
	case "runmute":
		_, err = m.Client.EditBanned(chatID, userID, &telegram.BannedOptions{Unmute: true})
	case "rpunch":
		_, err = m.Client.KickParticipant(chatID, userID)
	}
	if err != nil {
		m.Respond(fmt.Sprintf("❌ Remote action failed: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("✅ Executed <code>%s</code> on <code>%d</code> in chat <code>%d</code>.", cmd, userID, chatID))
	return telegram.EndGroup
}

func aliveCmd(m *telegram.NewMessage) error {
	uptime := FormatDurationHuman(time.Since(config.StartTime))
	m.Respond(fmt.Sprintf(
		"✨ <b>%s is Alive!</b>\n\n"+
			"⏱️ <b>Uptime:</b> <code>%s</code>\n"+
			"⚡ <b>Engine:</b> Go + Gogram\n"+
			"💬 <b>Support:</b> %s\n"+
			"📢 <b>Channel:</b> %s",
		html.EscapeString(m.Client.Me().FirstName), uptime, config.SupportChat, config.SupportChannel,
	))
	return telegram.EndGroup
}

func repoCmd(m *telegram.NewMessage) error {
	m.Respond(fmt.Sprintf("🐾 <b>MeowGuardians</b>\nBuilt in Go with <code>gogram</code> & MongoDB.\n📢 Updates: %s\n💬 Support: %s", config.SupportChannel, config.SupportChat))
	return telegram.EndGroup
}

func toSmallCaps(s string) string {
	normal := "abcdefghijklmnopqrstuvwxyz"
	small := []rune("ᴀʙᴄᴅᴇғɢʜɪᴊᴋʟᴍɴᴏᴘǫʀsᴛᴜᴠᴡxʏᴢ")
	var sb strings.Builder
	for _, r := range strings.ToLower(s) {
		if idx := strings.IndexRune(normal, r); idx >= 0 {
			sb.WriteRune(small[idx])
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func toBoldSerif(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			sb.WriteRune(rune(0x1D400 + (r - 'A')))
		case r >= 'a' && r <= 'z':
			sb.WriteRune(rune(0x1D41A + (r - 'a')))
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func toMono(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			sb.WriteRune(rune(0x1D670 + (r - 'A')))
		case r >= 'a' && r <= 'z':
			sb.WriteRune(rune(0x1D68A + (r - 'a')))
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func styleCmd(m *telegram.NewMessage) error {
	txt := strings.TrimSpace(m.Args())
	if txt == "" {
		m.Respond("⚠️ Usage: <code>/style &lt;text&gt;</code>")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf(
		"<b>🎨 Styled Text:</b>\n\n• <code>%s</code>\n• <code>%s</code>\n• <code>%s</code>",
		html.EscapeString(toSmallCaps(txt)),
		html.EscapeString(toBoldSerif(txt)),
		html.EscapeString(toMono(txt)),
	))
	return telegram.EndGroup
}

func banAllCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || !IsOwnerOrSudo(m.SenderID()) {
		return telegram.EndGroup
	}
	members, _, err := m.Client.GetChatMembers(m.ChatID(), &telegram.ParticipantOptions{Limit: 200})
	if err != nil {
		m.Respond("❌ Failed to fetch members.")
		return telegram.EndGroup
	}
	banned := 0
	for _, p := range members {
		if p.User == nil || p.User.ID == m.Client.Me().ID || IsElevatedAny(p.User.ID) {
			continue
		}
		if isAdm, _ := helpers.IsChatAdmin(m.Client, m.ChatID(), p.User.ID); isAdm {
			continue
		}
		if _, err := m.Client.EditBanned(m.ChatID(), p.User.ID, &telegram.BannedOptions{Ban: true}); err == nil {
			banned++
		}
		time.Sleep(time.Duration(100+rand.Intn(100)) * time.Millisecond)
	}
	m.Respond(fmt.Sprintf("🔨 Banned <b>%d</b> members.", banned))
	return telegram.EndGroup
}
