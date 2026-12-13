package modules

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
)

func init() {
	AddHelp(
		"🌍 Web & Extras",
		"webextras_help",
		"<b>🌍 Web, Crypto, Anime & More</b>\n\n"+
			"• <code>/weather &lt;city&gt;</code> – Get weather info\n"+
			"• <code>/price &lt;coin&gt;</code> – Check crypto price (e.g. bitcoin, ethereum)\n"+
			"• <code>/cash &lt;amount&gt; &lt;from&gt; &lt;to&gt;</code> – Currency converter\n"+
			"• <code>/country &lt;name&gt;</code> – Country info\n"+
			"• <code>/git &lt;username&gt;</code> – GitHub user info\n"+
			"• <code>/waifu</code> – Random anime waifu image\n"+
			"• <code>/short &lt;url&gt;</code> – Shorten a URL\n"+
			"• <code>/bug &lt;text&gt;</code> – Report a bug to bot owners\n"+
			"• <code>s/old/new/</code> – Reply to a message to sed-replace text",
	)

	RegisterCmd([]string{"weather"}, "command:weather", weatherCmd)
	RegisterCmd([]string{"price"}, "command:price", cryptoPriceCmd)
	RegisterCmd([]string{"cash"}, "command:cash", cashConvertCmd)
	RegisterCmd([]string{"country"}, "command:country", countryCmd)
	RegisterCmd([]string{"git"}, "command:git", githubUserCmd)
	RegisterCmd([]string{"waifu"}, "command:waifu", waifuCmd)
	RegisterCmd([]string{"short"}, "command:short", shortURLCmd)
	RegisterCmd([]string{"bug"}, "command:bug", bugReportCmd)
}

func httpGetText(rawURL string) (string, error) {
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(rawURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return string(b), err
}

func weatherCmd(m *telegram.NewMessage) error {
	city := strings.TrimSpace(m.Args())
	if city == "" {
		m.Respond("⚠️ Usage: <code>/weather &lt;city&gt;</code>")
		return telegram.EndGroup
	}
	txt, err := httpGetText("https://wttr.in/" + url.PathEscape(city) + "?format=3")
	if err != nil || strings.TrimSpace(txt) == "" {
		m.Respond("❌ Could not fetch weather.")
		return telegram.EndGroup
	}
	m.Respond("🌤️ <b>Weather:</b> " + html.EscapeString(strings.TrimSpace(txt)))
	return telegram.EndGroup
}

func cryptoPriceCmd(m *telegram.NewMessage) error {
	coin := strings.ToLower(strings.TrimSpace(m.Args()))
	if coin == "" {
		m.Respond("⚠️ Usage: <code>/price bitcoin</code>")
		return telegram.EndGroup
	}
	var data map[string]map[string]float64
	if err := httpGetJSON("https://api.coingecko.com/api/v3/simple/price?ids="+url.QueryEscape(coin)+"&vs_currencies=usd,inr", &data); err != nil {
		m.Respond("❌ Failed to fetch crypto price.")
		return telegram.EndGroup
	}
	prices, ok := data[coin]
	if !ok {
		m.Respond("❌ Coin not found on CoinGecko (use full name like <code>bitcoin</code>, <code>solana</code>).")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("💰 <b>%s</b>\n• USD: <code>$%.4f</code>\n• INR: <code>₹%.2f</code>", strings.ToUpper(coin), prices["usd"], prices["inr"]))
	return telegram.EndGroup
}

func cashConvertCmd(m *telegram.NewMessage) error {
	args := strings.Fields(strings.ToUpper(m.Args()))
	if len(args) < 3 {
		m.Respond("⚠️ Usage: <code>/cash 100 USD INR</code>")
		return telegram.EndGroup
	}
	amt, err := strconv.ParseFloat(args[0], 64)
	if err != nil {
		m.Respond("❌ Invalid amount.")
		return telegram.EndGroup
	}
	var res struct {
		Result string             `json:"result"`
		Rates  map[string]float64 `json:"rates"`
	}
	if err := httpGetJSON("https://open.er-api.com/v6/latest/"+url.PathEscape(args[1]), &res); err != nil || res.Result != "success" {
		m.Respond("❌ Failed to fetch exchange rates.")
		return telegram.EndGroup
	}
	rate, ok := res.Rates[args[2]]
	if !ok {
		m.Respond("❌ Unknown target currency.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("💱 <code>%.2f %s</code> = <b>%.2f %s</b>", amt, args[1], amt*rate, args[2]))
	return telegram.EndGroup
}

func countryCmd(m *telegram.NewMessage) error {
	name := strings.TrimSpace(m.Args())
	if name == "" {
		m.Respond("⚠️ Usage: <code>/country India</code>")
		return telegram.EndGroup
	}
	var res []struct {
		Name struct {
			Common string `json:"common"`
		} `json:"name"`
		Capital    []string `json:"capital"`
		Region     string   `json:"region"`
		Population int64    `json:"population"`
	}
	if err := httpGetJSON("https://restcountries.com/v3.1/name/"+url.PathEscape(name), &res); err != nil || len(res) == 0 {
		m.Respond("❌ Country not found.")
		return telegram.EndGroup
	}
	c := res[0]
	capStr := "N/A"
	if len(c.Capital) > 0 {
		capStr = c.Capital[0]
	}
	m.Respond(fmt.Sprintf("🌍 <b>%s</b>\n<b>Capital:</b> %s\n<b>Region:</b> %s\n<b>Population:</b> %d",
		html.EscapeString(c.Name.Common), html.EscapeString(capStr), html.EscapeString(c.Region), c.Population))
	return telegram.EndGroup
}

func githubUserCmd(m *telegram.NewMessage) error {
	user := strings.TrimSpace(m.Args())
	if user == "" {
		m.Respond("⚠️ Usage: <code>/git &lt;username&gt;</code>")
		return telegram.EndGroup
	}
	var res struct {
		Login       string `json:"login"`
		Name        string `json:"name"`
		Bio         string `json:"bio"`
		PublicRepos int    `json:"public_repos"`
		Followers   int    `json:"followers"`
		HTMLURL     string `json:"html_url"`
	}
	if err := httpGetJSON("https://api.github.com/users/"+url.PathEscape(user), &res); err != nil || res.Login == "" {
		m.Respond("❌ GitHub user not found.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🐙 <b>GitHub: %s</b>\n<b>Name:</b> %s\n<b>Repos:</b> %d | <b>Followers:</b> %d\n<b>Bio:</b> %s\n🔗 %s",
		html.EscapeString(res.Login), html.EscapeString(res.Name), res.PublicRepos, res.Followers, html.EscapeString(res.Bio), res.HTMLURL))
	return telegram.EndGroup
}

func waifuCmd(m *telegram.NewMessage) error {
	var res struct {
		URL string `json:"url"`
	}
	if err := httpGetJSON("https://api.waifu.pics/sfw/waifu", &res); err != nil || res.URL == "" {
		m.Respond("❌ Failed to fetch waifu image.")
		return telegram.EndGroup
	}
	_, err := m.Client.SendMedia(m.ChatID(), res.URL, &telegram.MediaOptions{Caption: "✨ Waifu"})
	if err != nil {
		m.Respond(res.URL)
	}
	return telegram.EndGroup
}

func shortURLCmd(m *telegram.NewMessage) error {
	raw := strings.TrimSpace(m.Args())
	if raw == "" {
		m.Respond("⚠️ Usage: <code>/short https://example.com</code>")
		return telegram.EndGroup
	}
	short, err := httpGetText("https://tinyurl.com/api-create.php?url=" + url.QueryEscape(raw))
	if err != nil || !strings.HasPrefix(short, "http") {
		m.Respond("❌ Failed to shorten URL.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🔗 <b>Short URL:</b> <code>%s</code>", html.EscapeString(short)))
	return telegram.EndGroup
}

func bugReportCmd(m *telegram.NewMessage) error {
	desc := strings.TrimSpace(m.Args())
	if desc == "" {
		m.Respond("⚠️ Usage: <code>/bug &lt;description&gt;</code>")
		return telegram.EndGroup
	}
	_, _ = m.Client.SendMessage(config.LoggerId, fmt.Sprintf("🐛 <b>Bug Report</b>\n<b>From:</b> %s (<code>%d</code>)\n<b>Chat:</b> <code>%d</code>\n<b>Report:</b> %s",
		MentionUser(m.Sender, m.SenderID()), m.SenderID(), m.ChatID(), html.EscapeString(desc)))
	m.Respond("✅ Bug report sent to the developers. Thank you!")
	return telegram.EndGroup
}

var sedRegex = regexp.MustCompile(`^s/([^/]+)/([^/]*)/(g|i)?$`)

func handleSedMessage(m *telegram.NewMessage) error {
	if !m.IsReply() || !strings.HasPrefix(m.Text(), "s/") {
		return nil
	}
	matches := sedRegex.FindStringSubmatch(strings.TrimSpace(m.Text()))
	if len(matches) < 3 {
		return nil
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Text() == "" {
		return nil
	}
	pattern := matches[1]
	repl := matches[2]
	flags := ""
	if len(matches) > 3 {
		flags = matches[3]
	}
	if strings.Contains(flags, "i") {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	var out string
	if strings.Contains(flags, "g") {
		out = re.ReplaceAllString(rep.Text(), repl)
	} else {
		loc := re.FindStringIndex(rep.Text())
		if loc != nil {
			out = rep.Text()[:loc[0]] + re.ReplaceAllString(rep.Text()[loc[0]:loc[1]], repl) + rep.Text()[loc[1]:]
		} else {
			out = rep.Text()
		}
	}
	_, _ = rep.Reply("Did you mean:\n" + html.EscapeString(out))
	return nil
}
