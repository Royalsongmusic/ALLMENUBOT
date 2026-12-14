package modules

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
)

func WebAppCmd(m *telegram.NewMessage) error {
	baseURL := strings.TrimSpace(config.WebAppUrl)
	if !validButtonURL(baseURL) {
		m.Respond("⚠️ Web dashboard URL is not configured correctly. Please set WEB_APP_URL to your deployed HTTPS dashboard URL.")
		return nil
	}

	// A normal URL button works from both group and private chats and opens
	// the deployed dashboard in the user's browser.
	u, err := url.Parse(baseURL)
	if err != nil {
		m.Respond("⚠️ Web dashboard URL is invalid. Check WEB_APP_URL.")
		return nil
	}
	if m.ChatID() != 0 && !m.IsPrivate() {
		q := u.Query()
		q.Set("chat_id", fmt.Sprintf("%d", m.ChatID()))
		u.RawQuery = q.Encode()
	}

	btn := telegram.NewKeyboard()
	btn.AddRow(telegram.Button.URL("🌐 Open Web Dashboard", u.String()))
	m.Respond("🌐 <b>MeowGuardians Web Dashboard</b>\nClick the button below to open the dashboard:", telegram.SendOptions{
		ReplyMarkup: btn.Build(),
	})
	return nil
}
