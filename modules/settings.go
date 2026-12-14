package modules

import (
	"fmt"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/config/helpers"
)

func settingsComm(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	if _, err := m.Delete(); err != nil && handleNeedPerm(err, m) {
		return telegram.EndGroup
	} else if err != nil {
		return L(m, "Modules -> settings -> m.Delete()", err)
	}
	if isadmin, err := helpers.IsChatAdmin(m.Client, m.ChatID(), m.SenderID()); err != nil {
		return L(m, "Modules -> settings-> helpers.IsChatAdmin()", err)
	} else if !isadmin {
		m.Respond("Access denied: Only group admins can use this command.")

		return telegram.EndGroup
	}

	if !validButtonURL(config.WebAppUrl) {
		m.Respond("⚠️ Web dashboard URL is not configured correctly. Please set WEB_APP_URL to a valid https:// link.")
		return nil
	}
	targetURL := fmt.Sprintf("%s?startapp=%d", strings.TrimSpace(config.WebAppUrl), m.ChatID())
	if !strings.Contains(config.WebAppUrl, "t.me/") {
		targetURL = fmt.Sprintf("%s/?chat_id=%d", strings.TrimRight(config.WebAppUrl, "/"), m.ChatID())
	}
	btn := telegram.NewKeyboard()
	btn.AddRow(
		telegram.Button.URL(
			"⚙️ Settings",
			targetURL,
		),
	)
	m.Respond("Configure Your chat settings by this WebApp Interface", telegram.SendOptions{
		ReplyMarkup: btn.Build(),
	})
	return nil
}
