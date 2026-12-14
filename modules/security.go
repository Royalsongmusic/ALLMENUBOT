package modules

import (
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/config/helpers"
	"main/database"
)

type chatbotLangOption struct {
	Code  string
	Label string
}

var chatbotLanguages = []chatbotLangOption{
	{Code: "en", Label: "🇺🇸 English"},
	{Code: "hi", Label: "🇮🇳 Hindi (हिन्दी)"},
	{Code: "hinglish", Label: "🇮🇳 Hinglish"},
	{Code: "ur", Label: "🇵🇰 Urdu (اردو)"},
	{Code: "bn", Label: "🇧🇩 Bengali (বাংলা)"},
	{Code: "pa", Label: "🇮🇳 Punjabi (ਪੰਜਾਬੀ)"},
	{Code: "ta", Label: "🇮🇳 Tamil (தமிழ்)"},
	{Code: "te", Label: "🇮🇳 Telugu (తెలుగు)"},
	{Code: "es", Label: "🇪🇸 Spanish (Español)"},
	{Code: "fr", Label: "🇫🇷 French (Français)"},
	{Code: "de", Label: "🇩🇪 German (Deutsch)"},
	{Code: "ar", Label: "🇸🇦 Arabic (العربية)"},
	{Code: "ru", Label: "🇷🇺 Russian (Русский)"},
	{Code: "id", Label: "🇮🇩 Indonesian"},
	{Code: "ja", Label: "🇯🇵 Japanese (日本語)"},
	{Code: "ko", Label: "🇰🇷 Korean (한국어)"},
}

func findChatbotLang(code string) (chatbotLangOption, bool) {
	for _, opt := range chatbotLanguages {
		if opt.Code == code {
			return opt, true
		}
	}
	return chatbotLangOption{}, false
}

func chatbotLangLabel(code string) string {
	if opt, ok := findChatbotLang(code); ok {
		return opt.Label
	}
	return "🇺🇸 English"
}

func buildChatbotLangKeyboard(selected string) *telegram.ReplyInlineMarkup {
	if selected == "" {
		selected = "en"
	}
	kb := telegram.NewKeyboard()
	btns := make([]telegram.KeyboardButton, 0, len(chatbotLanguages))
	for _, opt := range chatbotLanguages {
		label := opt.Label
		if opt.Code == selected {
			label = "✅ " + label
		}
		btns = append(btns, telegram.Button.Data(label, "chatbot_lang:"+opt.Code))
	}
	kb.NewColumn(2, btns...)
	kb.AddRow(telegram.Button.Data("🗑️ Close", "close"))
	return kb.Build()
}

func chatbotLangPromptText(selected string, enabledJustNow bool) string {
	header := "🌐 <b>Chatbot Language Settings</b>"
	if enabledJustNow {
		header = "🤖 <b>Chatbot Enabled!</b>"
	}
	return fmt.Sprintf(
		"%s\n\n"+
			"💬 <b>Which language would you like me to talk in?</b>\n"+
			"<i>(Kaunsi language me baat karna hai?)</i>\n\n"+
			"📌 <b>Current Language:</b> %s\n"+
			"👇 Tap any language button below:",
		header,
		chatbotLangLabel(selected),
	)
}

func init() {
	AddHelp(
		"🛡️ Security+",
		"security_help",
		"<b>🛡️ Advanced Group Security</b>\n\n"+
			"• <code>/antichannel &lt;on/off&gt;</code> – Delete messages sent as channels\n"+
			"• <code>/antiraid &lt;on/off&gt;</code> – Auto-kick new joiners during raid mode\n"+
			"• <code>/fsub &lt;@channel&gt;</code> / <code>/rmfsub</code> – Force users to join a channel before chatting\n"+
			"• <code>/captcha &lt;on/off&gt;</code> – Toggle join verification captcha\n"+
			"• <code>/autodemote &lt;on/off&gt;</code> – Toggle auto-demote protection\n"+
			"• <code>/chatbot &lt;on/off/lang&gt;</code> – Toggle AI/fun chatbot replies &amp; choose language",
	)

	RegisterCmd([]string{"antichannel"}, "command:antichannel", toggleExtraFieldCmd("anti_channel", "AntiChannel"))
	RegisterCmd([]string{"antiraid"}, "command:antiraid", toggleExtraFieldCmd("anti_raid", "AntiRaid"))
	RegisterCmd([]string{"captcha"}, "command:captcha", toggleExtraFieldCmd("captcha", "Captcha"))
	RegisterCmd([]string{"autodemote"}, "command:autodemote", toggleExtraFieldCmd("auto_demote", "AutoDemote"))
	RegisterCmd([]string{"chatbot"}, "command:chatbot", chatbotCmd)
	RegisterCmd([]string{"fsub"}, "command:fsub", fsubCmd)
	RegisterCmd([]string{"rmfsub"}, "command:rmfsub", rmfsubCmd)

	RegisterHandler("callback:^chatbot_lang:.*$", chatbotLangCB)
	RegisterHandler("callback:^chatbot_lang_menu$", chatbotLangMenuCB)
}

func isCallbackGroupAdmin(c *telegram.CallbackQuery) bool {
	if c == nil || c.SenderID == 0 {
		return false
	}
	if slices.Contains(config.OwnerId, c.SenderID) {
		return true
	}
	isAdm, err := helpers.IsChatAdmin(c.Client, c.ChatID, c.SenderID)
	return err == nil && isAdm
}

func chatbotCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "on":
		_ = database.SetGroupExtraField(m.ChatID(), "chatbot", true)
		ext := database.GetGroupExtras(m.ChatID())
		_, _ = m.Respond(chatbotLangPromptText(ext.ChatbotLang, true), telegram.SendOptions{
			ReplyMarkup: buildChatbotLangKeyboard(ext.ChatbotLang),
		})
	case "off":
		_ = database.SetGroupExtraField(m.ChatID(), "chatbot", false)
		_, _ = m.Respond("❌ <b>Chatbot</b> disabled.")
	case "lang", "language":
		ext := database.GetGroupExtras(m.ChatID())
		_, _ = m.Respond(chatbotLangPromptText(ext.ChatbotLang, false), telegram.SendOptions{
			ReplyMarkup: buildChatbotLangKeyboard(ext.ChatbotLang),
		})
	default:
		ext := database.GetGroupExtras(m.ChatID())
		status := "❌ Disabled"
		if ext.Chatbot {
			status = "✅ Enabled"
		}
		text := fmt.Sprintf(
			"🤖 <b>Chatbot Settings</b>\n\n"+
				"• <b>Status:</b> %s\n"+
				"• <b>Language:</b> %s\n\n"+
				"<b>Usage:</b> <code>/chatbot on</code> | <code>/chatbot off</code> | <code>/chatbot lang</code>\n\n"+
				"👇 Select a language below:",
			status,
			chatbotLangLabel(ext.ChatbotLang),
		)
		_, _ = m.Respond(text, telegram.SendOptions{
			ReplyMarkup: buildChatbotLangKeyboard(ext.ChatbotLang),
		})
	}
	return telegram.EndGroup
}

func chatbotLangCB(c *telegram.CallbackQuery) error {
	if !isCallbackGroupAdmin(c) {
		_, _ = c.Answer("⚠️ Only group admins can change chatbot language!", &telegram.CallbackOptions{Alert: true})
		return telegram.EndGroup
	}
	langCode := strings.TrimPrefix(string(c.Data), "chatbot_lang:")
	opt, ok := findChatbotLang(langCode)
	if !ok {
		_, _ = c.Answer("⚠️ Unknown language.", &telegram.CallbackOptions{Alert: true})
		return telegram.EndGroup
	}
	_ = database.SetGroupExtraField(c.ChatID, "chatbot", true)
	_ = database.SetGroupExtraField(c.ChatID, "chatbot_lang", opt.Code)
	_, _ = c.Answer("✅ Language set to " + opt.Label)

	kb := telegram.NewKeyboard()
	kb.AddRow(
		telegram.Button.Data("🔄 Change Language", "chatbot_lang_menu"),
		telegram.Button.Data("🗑️ Close", "close"),
	)
	text := fmt.Sprintf(
		"✅ <b>Chatbot Language Updated!</b>\n\n"+
			"🤖 <b>Status:</b> Enabled\n"+
			"🌐 <b>Language:</b> %s\n\n"+
			"💬 Reply to any of my messages in this group to chat with me!",
		opt.Label,
	)
	_, err := c.Edit(text, &telegram.SendOptions{ReplyMarkup: kb.Build()})
	return err
}

func chatbotLangMenuCB(c *telegram.CallbackQuery) error {
	if !isCallbackGroupAdmin(c) {
		_, _ = c.Answer("⚠️ Only group admins can change chatbot language!", &telegram.CallbackOptions{Alert: true})
		return telegram.EndGroup
	}
	_, _ = c.Answer("")
	ext := database.GetGroupExtras(c.ChatID)
	_, err := c.Edit(chatbotLangPromptText(ext.ChatbotLang, false), &telegram.SendOptions{
		ReplyMarkup: buildChatbotLangKeyboard(ext.ChatbotLang),
	})
	return err
}

func toggleExtraFieldCmd(field, label string) func(*telegram.NewMessage) error {
	return func(m *telegram.NewMessage) error {
		if !RequireGroupAdmin(m) {
			return telegram.EndGroup
		}
		arg := strings.ToLower(strings.TrimSpace(m.Args()))
		if arg == "on" {
			_ = database.SetGroupExtraField(m.ChatID(), field, true)
			m.Respond(fmt.Sprintf("✅ <b>%s</b> enabled.", label))
		} else if arg == "off" {
			_ = database.SetGroupExtraField(m.ChatID(), field, false)
			m.Respond(fmt.Sprintf("❌ <b>%s</b> disabled.", label))
		} else {
			m.Respond(fmt.Sprintf("⚠️ Usage: <code>/%s on</code> or <code>/%s off</code>", strings.ToLower(label), strings.ToLower(label)))
		}
		return telegram.EndGroup
	}
}

func fsubCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	ch := strings.TrimSpace(m.Args())
	if ch == "" {
		ext := database.GetGroupExtras(m.ChatID())
		if ext.FSubChannel == "" {
			m.Respond("⚠️ Usage: <code>/fsub @channelusername</code>")
		} else {
			m.Respond(fmt.Sprintf("📢 Current F-Sub channel: <code>%s</code>", html.EscapeString(ext.FSubChannel)))
		}
		return telegram.EndGroup
	}
	_ = database.SetGroupExtraField(m.ChatID(), "fsub_channel", ch)
	m.Respond(fmt.Sprintf("✅ Force-Subscribe enabled for <code>%s</code>. Make sure I'm an admin in that channel!", html.EscapeString(ch)))
	return telegram.EndGroup
}

func rmfsubCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.SetGroupExtraField(m.ChatID(), "fsub_channel", "")
	m.Respond("✅ Force-Subscribe disabled.")
	return telegram.EndGroup
}

func handleSecurityExtras(m *telegram.NewMessage) error {
	if m.IsPrivate() {
		return nil
	}
	ext := database.GetGroupExtras(m.ChatID())

	// AntiChannel: if message is sent by a channel (Sender == nil or SenderChat != nil)
	if ext.AntiChannel && m.Sender == nil {
		_, _ = m.Delete()
		return telegram.EndGroup
	}

	// Force Subscribe check
	if ext.FSubChannel != "" && m.Sender != nil && !IsUserProtected(m.Client, m.ChatID(), m.SenderID()) {
		_, err := m.Client.GetChatMember(ext.FSubChannel, m.SenderID())
		if err != nil {
			_, _ = m.Delete()
			uname := strings.TrimPrefix(ext.FSubChannel, "@")
			markup := telegram.Button.Keyboard(
				telegram.Button.Row(
					telegram.Button.URL("📢 Join Channel", "https://t.me/"+uname),
				),
			)
			_, _ = m.Respond(fmt.Sprintf("⚠️ %s, please join <b>%s</b> before sending messages here!", MentionUser(m.Sender, m.SenderID()), html.EscapeString(ext.FSubChannel)), telegram.SendOptions{ReplyMarkup: markup})
			return telegram.EndGroup
		}
	}

	return nil
}
