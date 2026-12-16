package modules

import (
	"fmt"
	"html"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/config/helpers"
	"main/database"
)

var startMsG string = `<b>🛡 Hello <a href="tg://user?id=%d">%s</a>!</b> 👋  
I'm <b><a href="tg://user?id=%d">%s</a></b>, your group’s security bot keeping chats clean and safe.

📣 Stay informed with instant alerts.  
✅ Add me now and I’ll start protecting your group!`

func startCB(c *telegram.CallbackQuery) error {
	c.Answer("")
	cl := c.Client.Me()
	caption := fmt.Sprintf(startMsG,
		c.Sender.ID, strings.TrimSpace(c.Sender.FirstName+" "+c.Sender.LastName),
		cl.ID, cl.FirstName)

	btn := telegram.NewKeyboard()
	btn.AddRow(
		telegram.Button.URL("🔄 Update Channel", config.SupportChannel),
		telegram.Button.URL("💬 Update Group", config.SupportChat),
	)
	btn.AddRow(
		telegram.Button.Data("❓ Help & Modules", "help"),
		telegram.Button.Data("📋 All Commands", "all_cmds_page:0"),
	)
	btn.AddRow(
		telegram.Button.URL("🌐 Web Dashboard", config.WebAppUrl),
	)
	btn.AddRow(
		telegram.Button.URL("➕ Add me to Your Group",
			fmt.Sprintf("https://t.me/%s?startgroup=s&admin=delete_messages+invite_users", c.Client.Me().Username),
		),
	)

	replyMarkup := btn.Build()
	c.Edit(caption, &telegram.SendOptions{
		ReplyMarkup: replyMarkup,
	})
	return telegram.EndGroup
}

func start(m *telegram.NewMessage) error {
	if m.ChatType() == telegram.EntityUser {

		args := strings.Fields(m.Text())
		if len(args) >= 2 {
			modName := args[1]
			if strings.HasPrefix(modName, "help") {
				return help(m)
			} else if strings.HasPrefix(modName, "info_") {
				userIDStr := strings.TrimPrefix(modName, "info_")
				userID, err := strconv.ParseInt(userIDStr, 10, 64)
				if err != nil {
					return err
				}

				peer, err := m.Client.GetPeer(userID)
				if err != nil {
					return err
				}

				var (
					Name  string
					ID    int64
					Link1 string
					Link2 string
				)

				switch p := peer.(type) {
				case *telegram.UserObj:
					ID = p.ID
					Name = strings.TrimSpace(p.FirstName + " " + p.LastName)
					Link2 = fmt.Sprintf("tg://openmessage?user_id=%d", ID)
					if p.Username != "" {
						Link1 = fmt.Sprintf("t.me/%s", p.Username)
					} else {
						Link1 = fmt.Sprintf("tg://user?id=%d", ID)
					}
				case *telegram.Channel:
					ID = p.ID
					Name = p.Title
					if p.Username != "" {
						Link1 = "https://t.me/" + p.Username
						Link2 = Link1
					} else {
						Link1 = fmt.Sprintf("https://t.me/c/%d/%d", ID, m.ID)
						Link2 = Link1
					}

				}

				info := fmt.Sprintf(`
Name: %s
Id: %d
Link: <a href="%s">Link 1</a> <a href="%s">Link 2</a>`,
					Name, ID, Link1, Link2)

				return m.E(m.Respond(info))
			}

			if h := GetHelp(modName); h != "" {
				return m.E(m.Respond(h))
			}
		}

		userFullName := strings.TrimSpace(m.Sender.FirstName + " " + m.Sender.LastName)
		botName := strings.TrimSpace(m.Client.Me().FirstName)

		caption := fmt.Sprintf(startMsG,
			m.Sender.ID, userFullName,
			m.Client.Me().ID, botName)

		btn := telegram.NewKeyboard()
		btn.AddRow(
			telegram.Button.URL("🔄 Update Channel", config.SupportChannel),
			telegram.Button.URL("💬 Update Group", config.SupportChat),
		)
		btn.AddRow(
			telegram.Button.Data("❓ Help & Modules", "help"),
			telegram.Button.Data("📋 All Commands", "all_cmds_page:0"),
		)
		btn.AddRow(
			telegram.Button.URL("🌐 Web Dashboard", config.WebAppUrl),
		)
		btn.AddRow(
			telegram.Button.URL("➕ Add me to Your Group",
				fmt.Sprintf("https://t.me/%s?startgroup=s&admin=delete_messages+invite_users", m.Client.Me().Username),
			),
		)

		replyMarkup := btn.Build()

		// Record the user and notify the logger on EVERY /start command.
		// The served-user database remains useful for unique-user statistics,
		// but it must not suppress repeated start notifications.
		_ = database.AddServedUser(m.Sender.ID)
		if config.LoggerId != 0 {
			userName := strings.TrimSpace(m.Sender.FirstName + " " + m.Sender.LastName)
			if userName == "" {
				userName = "Unknown"
			}
			username := "N/A"
			if m.Sender.Username != "" {
				username = "@" + html.EscapeString(m.Sender.Username)
			}
			logText := fmt.Sprintf(
				"🚀 <b>User Started the Bot</b>\n"+
					"━━━━━━━━━━━━━━━━━\n"+
					"👤 <b>Name:</b> %s\n"+
					"🆔 <b>User ID:</b> <code>%d</code>\n"+
					"🔗 <b>Username:</b> %s\n"+
					"🕒 <b>Date:</b> %s\n"+
					"━━━━━━━━━━━━━━━━━",
				html.EscapeString(userName), m.Sender.ID, username,
				time.Now().Format("02 Jan 2006 15:04:05"),
			)
			_, _ = m.Client.SendMessage(config.LoggerId, logText)
		}
		// Try the configured welcome media first, then the built-in remote
		// fallback. The repository's assets/welcome.jpg may be empty in some
		// source archives, so do not treat mere file existence as a valid image.
		opts := &telegram.MediaOptions{Caption: caption, ReplyMarkup: replyMarkup}
		startImages := []string{
			strings.TrimSpace(config.StartImage),
			"https://files.catbox.moe/w7qaj7.jpg",
		}
		tried := make(map[string]bool)
		for _, startImage := range startImages {
			if startImage == "" || tried[startImage] {
				continue
			}
			tried[startImage] = true

			if strings.HasPrefix(startImage, "https://") || strings.HasPrefix(startImage, "http://") {
				if _, mediaErr := m.RespondMedia(startImage, *opts); mediaErr == nil {
					return nil
				} else {
					log.Printf("start welcome image URL failed (%s): %v", startImage, mediaErr)
				}
				continue
			}

			if info, statErr := os.Stat(startImage); statErr == nil && !info.IsDir() && info.Size() > 100 {
				if _, mediaErr := m.Client.SendMedia(m.ChatID(), startImage, opts); mediaErr == nil {
					return nil
				} else {
					log.Printf("start welcome local image failed (%s): %v", startImage, mediaErr)
				}
			} else {
				log.Printf("start welcome image file is missing or empty (%s)", startImage)
			}
		}

		// SendOptions is passed by value (not by pointer) to Respond.
		_, sendErr := m.Respond(caption, telegram.SendOptions{
			ReplyMarkup: replyMarkup,
		})
		return m.E(nil, sendErr)

	}

	if IsBasicGroup(m) {
		msg := `⚠️ Warning: I can't function in a basic group!

To use my features, please upgrade this group to a supergroup.

✅ How to upgrade:
1. Go to Group Settings.
2. Tap on "Chat History" and set it to "Visible".
3. Re-add me, and I'll be ready to help!`

		m.Respond(msg)
		m.Delete()
		m.Client.LeaveChannel(m.ChatID(), true)
	}

	// Supergroup Chat
	if IsSupergroup(m) {
		database.AddServedChat(m.ChatID())
		if !helpers.WarnIfLackOfPms(m.Client, m, m.ChatID()) {
			return nil
		}

		return m.E(m.Respond("✅ I am active and ready to protect this supergroup!"))
	}

	return nil
}
