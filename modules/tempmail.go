package modules

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

type mailSession struct {
	Address  string
	Password string
	Token    string
}

var (
	mailMu       sync.Mutex
	mailSessions = make(map[int64]*mailSession)
)

func init() {
	AddHelp(
		"📧 Temp-Mail",
		"tempmail_help",
		"<b>📧 Temporary Email</b>\n\n"+
			"• <code>/genmail</code> – Generate a temporary email address\n"+
			"• <code>/checkmail</code> – Check your temporary inbox\n"+
			"• <code>/domains</code> – List available temp-mail domains",
	)

	RegisterCmd([]string{"genmail"}, "command:genmail", genMailCmd)
	RegisterCmd([]string{"checkmail"}, "command:checkmail", checkMailCmd)
	RegisterCmd([]string{"domains"}, "command:domains", domainsCmd)
}

func mailHTTP(method, urlStr, token string, body any) ([]byte, int, error) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, urlStr, r)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return data, resp.StatusCode, nil
}

func fetchMailDomains() ([]string, error) {
	b, code, err := mailHTTP("GET", "https://api.mail.tm/domains", "", nil)
	if err != nil || code >= 400 {
		return nil, fmt.Errorf("failed to fetch domains")
	}
	var res struct {
		Members []struct {
			Domain string `json:"domain"`
		} `json:"hydra:member"`
	}
	if err := json.Unmarshal(b, &res); err != nil {
		return nil, err
	}
	var out []string
	for _, m := range res.Members {
		out = append(out, m.Domain)
	}
	return out, nil
}

func domainsCmd(m *telegram.NewMessage) error {
	domains, err := fetchMailDomains()
	if err != nil || len(domains) == 0 {
		m.Respond("❌ Could not fetch temp-mail domains right now.")
		return telegram.EndGroup
	}
	m.Respond("<b>📧 Available Domains:</b>\n<code>" + strings.Join(domains, "</code>\n<code>") + "</code>")
	return telegram.EndGroup
}

func genMailCmd(m *telegram.NewMessage) error {
	domains, err := fetchMailDomains()
	if err != nil || len(domains) == 0 {
		m.Respond("❌ Temp-mail service unavailable right now.")
		return telegram.EndGroup
	}
	rb := make([]byte, 5)
	_, _ = rand.Read(rb)
	user := "meow" + hex.EncodeToString(rb)
	addr := user + "@" + domains[0]
	pass := hex.EncodeToString(rb) + "A1!"

	_, code, err := mailHTTP("POST", "https://api.mail.tm/accounts", "", map[string]string{
		"address":  addr,
		"password": pass,
	})
	if err != nil || code >= 400 {
		m.Respond("❌ Failed to create temp-mail account.")
		return telegram.EndGroup
	}

	tokBytes, code2, err := mailHTTP("POST", "https://api.mail.tm/token", "", map[string]string{
		"address":  addr,
		"password": pass,
	})
	if err != nil || code2 >= 400 {
		m.Respond("❌ Failed to authenticate temp-mail session.")
		return telegram.EndGroup
	}
	var tok struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(tokBytes, &tok)

	mailMu.Lock()
	mailSessions[m.SenderID()] = &mailSession{Address: addr, Password: pass, Token: tok.Token}
	mailMu.Unlock()

	m.Respond(fmt.Sprintf("📧 <b>Your Temporary Email:</b>\n<code>%s</code>\n\nUse <code>/checkmail</code> to check incoming messages.", html.EscapeString(addr)))
	return telegram.EndGroup
}

func checkMailCmd(m *telegram.NewMessage) error {
	mailMu.Lock()
	sess, ok := mailSessions[m.SenderID()]
	mailMu.Unlock()
	if !ok || sess.Token == "" {
		m.Respond("⚠️ Generate an email first with <code>/genmail</code>.")
		return telegram.EndGroup
	}

	b, code, err := mailHTTP("GET", "https://api.mail.tm/messages", sess.Token, nil)
	if err != nil || code >= 400 {
		m.Respond("❌ Failed to check inbox.")
		return telegram.EndGroup
	}
	var res struct {
		Members []struct {
			From struct {
				Address string `json:"address"`
			} `json:"from"`
			Subject string `json:"subject"`
			Intro   string `json:"intro"`
		} `json:"hydra:member"`
	}
	_ = json.Unmarshal(b, &res)
	if len(res.Members) == 0 {
		m.Respond(fmt.Sprintf("📭 Inbox for <code>%s</code> is empty.", html.EscapeString(sess.Address)))
		return telegram.EndGroup
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>📬 Inbox (%s):</b>\n\n", html.EscapeString(sess.Address)))
	for i, msg := range res.Members {
		if i >= 5 {
			break
		}
		sb.WriteString(fmt.Sprintf("<b>From:</b> <code>%s</code>\n<b>Subject:</b> %s\n<i>%s</i>\n\n",
			html.EscapeString(msg.From.Address),
			html.EscapeString(msg.Subject),
			html.EscapeString(msg.Intro),
		))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}
