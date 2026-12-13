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
		"👋 Welcome",
		"welcome_help",
		"<b>👋 Welcome & Goodbye</b>\n\n"+
			"• <code>/welcome &lt;on/off&gt;</code> – Toggle welcome messages\n"+
			"• <code>/goodbye &lt;on/off&gt;</code> – Toggle goodbye messages\n"+
			"• <code>/setwelcome &lt;text&gt;</code> – Set custom welcome text (placeholders: <code>{first}</code>, <code>{mention}</code>, <code>{username}</code>, <code>{id}</code>, <code>{chatname}</code>)\n"+
			"• <code>/setgoodbye &lt;text&gt;</code> – Set custom goodbye text\n"+
			"• <code>/resetwelcome</code> – Reset welcome text to default\n"+
			"• <code>/resetgoodbye</code> – Reset goodbye text to default\n"+
			"• <code>/cleanwelcome &lt;on/off&gt;</code> – Delete previous welcome message when a new user joins\n"+
			"• <code>/welcomemute &lt;on/off&gt;</code> – Mute new members until they tap a button",
	)

	RegisterCmd([]string{"welcome"}, "command:welcome", welcomeToggleCmd)
	RegisterCmd([]string{"goodbye"}, "command:goodbye", goodbyeToggleCmd)
	RegisterCmd([]string{"setwelcome"}, "command:setwelcome", setWelcomeCmd)
	RegisterCmd([]string{"setgoodbye"}, "command:setgoodbye", setGoodbyeCmd)
	RegisterCmd([]string{"resetwelcome"}, "command:resetwelcome", resetWelcomeCmd)
	RegisterCmd([]string{"resetgoodbye"}, "command:resetgoodbye", resetGoodbyeCmd)
	RegisterCmd([]string{"cleanwelcome"}, "command:cleanwelcome", cleanWelcomeCmd)
	RegisterCmd([]string{"welcomemute"}, "command:welcomemute", welcomeMuteCmd)
	RegisterHandler("callback:wmute_.*", welcomeMuteVerifyCB)
}

func formatWelcomeText(tpl string, u *telegram.UserObj, userID int64, chatTitle string) string {
	first := "User"
	username := ""
	if u != nil {
		if u.FirstName != "" {
			first = html.EscapeString(u.FirstName)
		}
		if u.Username != "" {
			username = "@" + u.Username
		}
	}
	r := strings.NewReplacer(
		"{first}", first,
		"{mention}", MentionUser(u, userID),
		"{username}", username,
		"{id}", fmt.Sprintf("%d", userID),
		"{chatname}", html.EscapeString(chatTitle),
	)
	return r.Replace(tpl)
}

func handleMemberParticipantUpdate(m *telegram.ParticipantUpdate) error {
	chatID := m.ChannelID()
	if chatID == 0 {
		return nil
	}
	userID := m.UserID()
	if userID == 0 {
		return nil
	}

	// Global ban & AntiRaid enforcement on join
	if m.IsAdded() {
		if gb, ok := database.GetGBan(userID); ok {
			_, _ = m.Client.EditBanned(chatID, userID, &telegram.BannedOptions{Ban: true})
			_, _ = m.Client.SendMessage(chatID, fmt.Sprintf("🚫 <b>Global Ban:</b> %s was automatically banned.\n<b>Reason:</b> %s", MentionUser(m.User, userID), html.EscapeString(gb.Reason)))
			return nil
		}
		if ext := database.GetGroupExtras(chatID); ext.AntiRaid && !IsUserProtected(m.Client, chatID, userID) {
			_, _ = m.Client.KickParticipant(chatID, userID)
			_, _ = m.Client.SendMessage(chatID, fmt.Sprintf("🛡️ <b>Anti-Raid:</b> Kicked %s.", MentionUser(m.User, userID)))
			return nil
		}
	}

	cfg := database.GetWelcomeConfig(chatID)
	chatTitle := "this group"
	if m.Channel != nil && m.Channel.Title != "" {
		chatTitle = m.Channel.Title
	}

	if m.IsAdded() && cfg.WelcomeOn {
		if cfg.CleanWelOn && cfg.CleanWelcome != 0 {
			_, _ = m.Client.DeleteMessages(chatID, []int32{cfg.CleanWelcome})
		}

		text := formatWelcomeText(cfg.WelcomeText, m.User, userID, chatTitle)
		var opts telegram.SendOptions
		if cfg.WelcomeMute && !IsUserProtected(m.Client, chatID, userID) {
			_, _ = m.Client.EditBanned(chatID, userID, &telegram.BannedOptions{Mute: true})
			opts.ReplyMarkup = telegram.Button.Keyboard(
				telegram.Button.Row(
					telegram.Button.Data("✅ Click here to unmute", fmt.Sprintf("wmute_%d", userID)),
				),
			)
		}
		sent, err := m.Client.SendMessage(chatID, text, &opts)
		if err == nil && sent != nil && cfg.CleanWelOn {
			_ = database.UpdateWelcomeField(chatID, "clean_welcome_msg_id", sent.ID)
		}
	} else if (m.IsLeft() || m.IsKicked() || m.IsBanned()) && cfg.GoodbyeOn {
		text := formatWelcomeText(cfg.GoodbyeText, m.User, userID, chatTitle)
		_, _ = m.Client.SendMessage(chatID, text)
	}
	return nil
}

func welcomeMuteVerifyCB(c *telegram.CallbackQuery) error {
	data := string(c.Data)
	uidStr := strings.TrimPrefix(data, "wmute_")
	if uidStr != fmt.Sprintf("%d", c.SenderID) {
		_, err := c.Answer("⚠️ This button is not for you!", &telegram.CallbackOptions{Alert: true})
		return err
	}
	if _, err := c.Client.EditBanned(c.ChatID, c.SenderID, &telegram.BannedOptions{Unmute: true}); err != nil {
		_, ansErr := c.Answer("❌ Could not unmute you.", &telegram.CallbackOptions{Alert: true})
		return ansErr
	}
	_, _ = c.Answer("✅ Verified! You can now speak.", &telegram.CallbackOptions{Alert: true})
	_, _ = c.Edit("✅ User verified and unmuted!")
	return nil
}

func welcomeToggleCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "on", "yes":
		_ = database.UpdateWelcomeField(m.ChatID(), "welcome_on", true)
		m.Respond("✅ Welcome messages <b>enabled</b>.")
	case "off", "no":
		_ = database.UpdateWelcomeField(m.ChatID(), "welcome_on", false)
		m.Respond("❌ Welcome messages <b>disabled</b>.")
	default:
		m.Respond("⚠️ Usage: <code>/welcome on</code> or <code>/welcome off</code>")
	}
	return telegram.EndGroup
}

func goodbyeToggleCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "on", "yes":
		_ = database.UpdateWelcomeField(m.ChatID(), "goodbye_on", true)
		m.Respond("✅ Goodbye messages <b>enabled</b>.")
	case "off", "no":
		_ = database.UpdateWelcomeField(m.ChatID(), "goodbye_on", false)
		m.Respond("❌ Goodbye messages <b>disabled</b>.")
	default:
		m.Respond("⚠️ Usage: <code>/goodbye on</code> or <code>/goodbye off</code>")
	}
	return telegram.EndGroup
}

func setWelcomeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	text := strings.TrimSpace(m.Args())
	if text == "" && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			text = rep.Text()
		}
	}
	if text == "" {
		m.Respond("⚠️ Provide welcome text or reply to a message.")
		return telegram.EndGroup
	}
	_ = database.UpdateWelcomeField(m.ChatID(), "welcome_text", text)
	_ = database.UpdateWelcomeField(m.ChatID(), "welcome_on", true)
	m.Respond("✅ Custom welcome message saved!")
	return telegram.EndGroup
}

func setGoodbyeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	text := strings.TrimSpace(m.Args())
	if text == "" && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			text = rep.Text()
		}
	}
	if text == "" {
		m.Respond("⚠️ Provide goodbye text or reply to a message.")
		return telegram.EndGroup
	}
	_ = database.UpdateWelcomeField(m.ChatID(), "goodbye_text", text)
	_ = database.UpdateWelcomeField(m.ChatID(), "goodbye_on", true)
	m.Respond("✅ Custom goodbye message saved!")
	return telegram.EndGroup
}

func resetWelcomeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.UpdateWelcomeField(m.ChatID(), "welcome_text", "")
	m.Respond("✅ Welcome message reset to default.")
	return telegram.EndGroup
}

func resetGoodbyeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.UpdateWelcomeField(m.ChatID(), "goodbye_text", "")
	m.Respond("✅ Goodbye message reset to default.")
	return telegram.EndGroup
}

func cleanWelcomeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	if arg == "on" {
		_ = database.UpdateWelcomeField(m.ChatID(), "clean_welcome_on", true)
		m.Respond("✅ Clean welcome <b>enabled</b>.")
	} else if arg == "off" {
		_ = database.UpdateWelcomeField(m.ChatID(), "clean_welcome_on", false)
		m.Respond("❌ Clean welcome <b>disabled</b>.")
	} else {
		m.Respond("⚠️ Usage: <code>/cleanwelcome on</code> or <code>/cleanwelcome off</code>")
	}
	return telegram.EndGroup
}

func welcomeMuteCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	if arg == "on" {
		_ = database.UpdateWelcomeField(m.ChatID(), "welcome_mute", true)
		m.Respond("✅ Welcome mute <b>enabled</b>.")
	} else if arg == "off" {
		_ = database.UpdateWelcomeField(m.ChatID(), "welcome_mute", false)
		m.Respond("❌ Welcome mute <b>disabled</b>.")
	} else {
		m.Respond("⚠️ Usage: <code>/welcomemute on</code> or <code>/welcomemute off</code>")
	}
	return telegram.EndGroup
}
