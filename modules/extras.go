package modules

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

var (
	tagAllMu     sync.Mutex
	tagAllActive = make(map[int64]bool)
)

func init() {
	AddHelp(
		"🛠️ Utilities",
		"utils_help",
		"<b>🛠️ Utilities & Extras</b>\n\n"+
			"• <code>/tagall [message]</code> – Mention all members (<code>/cancel</code> to stop)\n"+
			"• <code>/password [length]</code> – Generate a strong random password\n"+
			"• <code>/ip &lt;address&gt;</code> – Lookup IP geolocation info\n"+
			"• <code>/wiki &lt;query&gt;</code> – Search Wikipedia\n"+
			"• <code>/ud &lt;term&gt;</code> – Search Urban Dictionary\n"+
			"• <code>/json</code> – Dump replied message JSON",
	)

	RegisterCmd([]string{"tagall"}, "command:tagall", tagAllCmd)
	RegisterCmd([]string{"cancel"}, "command:cancel", cancelTagAllCmd)
	RegisterCmd([]string{"password"}, "command:password", passwordCmd)
	RegisterCmd([]string{"ip"}, "command:ip", ipLookupCmd)
	RegisterCmd([]string{"wiki"}, "command:wiki", wikiCmd)
	RegisterCmd([]string{"ud"}, "command:ud", udCmd)
	RegisterCmd([]string{"json"}, "command:json", jsonDumpCmd)
}

func tagAllCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	chatID := m.ChatID()
	tagAllMu.Lock()
	if tagAllActive[chatID] {
		tagAllMu.Unlock()
		m.Respond("⚠️ Tagging is already in progress. Use <code>/cancel</code> to stop it.")
		return telegram.EndGroup
	}
	tagAllActive[chatID] = true
	tagAllMu.Unlock()

	defer func() {
		tagAllMu.Lock()
		delete(tagAllActive, chatID)
		tagAllMu.Unlock()
	}()

	members, _, err := m.Client.GetChatMembers(chatID, &telegram.ParticipantOptions{Limit: 200})
	if err != nil {
		m.Respond("❌ Failed to fetch chat members.")
		return telegram.EndGroup
	}

	msgText := strings.TrimSpace(m.Args())
	var batch []string
	for _, p := range members {
		tagAllMu.Lock()
		active := tagAllActive[chatID]
		tagAllMu.Unlock()
		if !active {
			m.Respond("🛑 TagAll cancelled.")
			return telegram.EndGroup
		}
		if p.User == nil || p.User.Bot || p.User.Deleted {
			continue
		}
		batch = append(batch, MentionUser(p.User, p.User.ID))
		if len(batch) == 5 {
			text := strings.Join(batch, " ")
			if msgText != "" {
				text = html.EscapeString(msgText) + "\n\n" + text
			}
			_, _ = m.Client.SendMessage(chatID, text)
			batch = nil
			time.Sleep(1500 * time.Millisecond)
		}
	}
	if len(batch) > 0 {
		text := strings.Join(batch, " ")
		if msgText != "" {
			text = html.EscapeString(msgText) + "\n\n" + text
		}
		_, _ = m.Client.SendMessage(chatID, text)
	}
	return telegram.EndGroup
}

func cancelTagAllCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	tagAllMu.Lock()
	tagAllActive[m.ChatID()] = false
	tagAllMu.Unlock()
	m.Respond("🛑 Cancelling TagAll...")
	return telegram.EndGroup
}

func passwordCmd(m *telegram.NewMessage) error {
	length := 16
	if arg := strings.TrimSpace(m.Args()); arg != "" {
		var n int
		if _, err := fmt.Sscanf(arg, "%d", &n); err == nil && n >= 6 && n <= 64 {
			length = n
		}
	}
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+"
	b := make([]byte, length)
	for i := range b {
		idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[idx.Int64()]
	}
	m.Respond(fmt.Sprintf("🔐 <b>Generated Password (%d chars):</b>\n<code>%s</code>", length, html.EscapeString(string(b))))
	return telegram.EndGroup
}

func httpGetJSON(rawURL string, target any) error {
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, target)
}

func ipLookupCmd(m *telegram.NewMessage) error {
	ip := strings.TrimSpace(m.Args())
	if ip == "" {
		m.Respond("⚠️ Usage: <code>/ip &lt;address&gt;</code>")
		return telegram.EndGroup
	}
	var data map[string]any
	if err := httpGetJSON("http://ip-api.com/json/"+url.PathEscape(ip), &data); err != nil {
		m.Respond("❌ Failed to query IP info.")
		return telegram.EndGroup
	}
	if data["status"] != "success" {
		m.Respond("❌ Invalid IP or lookup failed.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf(
		"🌐 <b>IP Info:</b> <code>%s</code>\n"+
			"<b>Country:</b> %v\n<b>Region:</b> %v\n<b>City:</b> %v\n<b>ISP:</b> %v\n<b>Timezone:</b> %v",
		html.EscapeString(ip), data["country"], data["regionName"], data["city"], data["isp"], data["timezone"],
	))
	return telegram.EndGroup
}

func wikiCmd(m *telegram.NewMessage) error {
	query := strings.TrimSpace(m.Args())
	if query == "" {
		m.Respond("⚠️ Usage: <code>/wiki &lt;query&gt;</code>")
		return telegram.EndGroup
	}
	var data struct {
		Title   string `json:"title"`
		Extract string `json:"extract"`
	}
	if err := httpGetJSON("https://en.wikipedia.org/api/rest_v1/page/summary/"+url.PathEscape(query), &data); err != nil || data.Extract == "" {
		m.Respond("❌ No Wikipedia article found.")
		return telegram.EndGroup
	}
	if len(data.Extract) > 1500 {
		data.Extract = data.Extract[:1500] + "..."
	}
	m.Respond(fmt.Sprintf("📚 <b>%s</b>\n\n%s", html.EscapeString(data.Title), html.EscapeString(data.Extract)))
	return telegram.EndGroup
}

func udCmd(m *telegram.NewMessage) error {
	term := strings.TrimSpace(m.Args())
	if term == "" {
		m.Respond("⚠️ Usage: <code>/ud &lt;term&gt;</code>")
		return telegram.EndGroup
	}
	var data struct {
		List []struct {
			Word       string `json:"word"`
			Definition string `json:"definition"`
			Example    string `json:"example"`
		} `json:"list"`
	}
	if err := httpGetJSON("https://api.urbandictionary.com/v0/define?term="+url.QueryEscape(term), &data); err != nil || len(data.List) == 0 {
		m.Respond("❌ No Urban Dictionary definition found.")
		return telegram.EndGroup
	}
	top := data.List[0]
	def := strings.ReplaceAll(strings.ReplaceAll(top.Definition, "[", ""), "]", "")
	ex := strings.ReplaceAll(strings.ReplaceAll(top.Example, "[", ""), "]", "")
	if len(def) > 1200 {
		def = def[:1200] + "..."
	}
	m.Respond(fmt.Sprintf("📖 <b>%s</b>\n\n%s\n\n<i>Example:</i>\n%s", html.EscapeString(top.Word), html.EscapeString(def), html.EscapeString(ex)))
	return telegram.EndGroup
}

func jsonDumpCmd(m *telegram.NewMessage) error {
	target := m
	if m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			target = rep
		}
	}
	b, err := json.MarshalIndent(target.Message, "", "  ")
	if err != nil {
		m.Respond("❌ Failed to marshal JSON.")
		return telegram.EndGroup
	}
	out := string(b)
	if len(out) > 3800 {
		out = out[:3800] + "\n..."
	}
	m.Respond("<pre>" + html.EscapeString(out) + "</pre>")
	return telegram.EndGroup
}
