package modules

import (
	"fmt"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
)

func WebAppCmd(m *telegram.NewMessage) error {
	if !validButtonURL(config.WebAppUrl) {
		m.Respond("⚠️ Web dashboard URL is not configured correctly. Please set WEB_APP_URL to a valid https:// link.")
		return nil
	}
	btn := telegram.NewKeyboard()
	targetURL := strings.TrimSpace(config.WebAppUrl)
	if strings.HasPrefix(targetURL, "http://t.me/") || strings.HasPrefix(targetURL, "https://t.me/") {
		if m.ChatID() != 0 && !m.IsPrivate() {
			targetURL = fmt.Sprintf("%s?startapp=%d", targetURL, m.ChatID())
		}
		btn.AddRow(
			telegram.Button.URL("🌐 Open Web Dashboard", targetURL),
		)
	} else if strings.HasPrefix(targetURL, "https://") {
		btn.AddRow(
			telegram.Button.WebView("🌐 Open Web Dashboard", targetURL),
		)
	} else {
		if m.ChatID() != 0 && !m.IsPrivate() {
			targetURL = fmt.Sprintf("%s/?chat_id=%d", strings.TrimRight(targetURL, "/"), m.ChatID())
		}
		btn.AddRow(
			telegram.Button.URL("🌐 Open Web Dashboard", targetURL),
		)
	}
	m.Respond("🌐 <b>MeowGuardians Web Dashboard</b>\nClick the button below to open the WebApp:", telegram.SendOptions{
		ReplyMarkup: btn.Build(),
	})
	return nil
}
