package modules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

func init() {
	AddHelp(
		"✨ Anime, Quiz & Tools",
		"apiextras_help",
		"<b>✨ Anime, Quiz, Calc, Lyrics & Tools</b>\n\n"+
			"• <code>/anime &lt;title&gt;</code> – Search anime on AniList\n"+
			"• <code>/calc &lt;a op b&gt;</code> – Simple calculator (+, -, *, /, %)\n"+
			"• <code>/time &lt;IANA timezone&gt;</code> – Current time (e.g. <code>Asia/Kolkata</code>)\n"+
			"• <code>/lyrics &lt;artist - song&gt;</code> – Search song lyrics\n"+
			"• <code>/paste [text]</code> – Upload text/reply to dpaste.org\n"+
			"• <code>/createqr &lt;text&gt;</code> – Generate QR code image\n"+
			"• <code>/quiz</code> – Get a random trivia question",
	)

	RegisterCmd([]string{"anime"}, "command:anime", animeCmd)
	RegisterCmd([]string{"calc"}, "command:calc", calcCmd)
	RegisterCmd([]string{"time"}, "command:time", timeZoneCmd)
	RegisterCmd([]string{"lyrics"}, "command:lyrics", lyricsCmd)
	RegisterCmd([]string{"paste"}, "command:paste", pasteCmd)
	RegisterCmd([]string{"createqr", "qr"}, "command:(createqr|qr)", createQRCmd)
	RegisterCmd([]string{"quiz"}, "command:quiz", quizCmd)
}

func animeCmd(m *telegram.NewMessage) error {
	query := strings.TrimSpace(m.Args())
	if query == "" {
		m.Respond("⚠️ Usage: <code>/anime &lt;title&gt;</code>")
		return telegram.EndGroup
	}
	gql := map[string]any{
		"query": `query ($search: String) { Media(search: $search, type: ANIME) { title { romaji english } episodes status averageScore siteUrl description(asHtml: false) } }`,
		"variables": map[string]string{
			"search": query,
		},
	}
	b, _ := json.Marshal(gql)
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Post("https://graphql.anilist.co", "application/json", bytes.NewReader(b))
	if err != nil {
		m.Respond("❌ Failed to query AniList.")
		return telegram.EndGroup
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	var res struct {
		Data struct {
			Media *struct {
				Title struct {
					Romaji  string `json:"romaji"`
					English string `json:"english"`
				} `json:"title"`
				Episodes     int    `json:"episodes"`
				Status       string `json:"status"`
				AverageScore int    `json:"averageScore"`
				SiteURL      string `json:"siteUrl"`
				Description  string `json:"description"`
			} `json:"Media"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &res); err != nil || res.Data.Media == nil {
		m.Respond("❌ Anime not found.")
		return telegram.EndGroup
	}
	a := res.Data.Media
	desc := strings.ReplaceAll(a.Description, "<br>", "\n")
	if len(desc) > 450 {
		desc = desc[:450] + "..."
	}
	title := a.Title.English
	if title == "" {
		title = a.Title.Romaji
	}
	m.Respond(fmt.Sprintf("🎬 <b>%s</b>\n<b>Status:</b> %s | <b>Episodes:</b> %d | <b>Score:</b> %d%%\n\n%s\n\n🔗 %s",
		html.EscapeString(title), html.EscapeString(a.Status), a.Episodes, a.AverageScore, html.EscapeString(desc), a.SiteURL))
	return telegram.EndGroup
}

func calcCmd(m *telegram.NewMessage) error {
	args := strings.Fields(m.Args())
	if len(args) != 3 {
		m.Respond("⚠️ Usage: <code>/calc 12 * 5</code>")
		return telegram.EndGroup
	}
	a, err1 := strconv.ParseFloat(args[0], 64)
	b, err2 := strconv.ParseFloat(args[2], 64)
	if err1 != nil || err2 != nil {
		m.Respond("❌ Invalid numbers.")
		return telegram.EndGroup
	}
	var res float64
	switch args[1] {
	case "+":
		res = a + b
	case "-":
		res = a - b
	case "*", "x":
		res = a * b
	case "/":
		if b == 0 {
			m.Respond("❌ Division by zero.")
			return telegram.EndGroup
		}
		res = a / b
	default:
		m.Respond("❌ Supported operators: <code>+</code>, <code>-</code>, <code>*</code>, <code>/</code>")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🧮 <code>%s %s %s</code> = <b>%g</b>", args[0], args[1], args[2], res))
	return telegram.EndGroup
}

func timeZoneCmd(m *telegram.NewMessage) error {
	tz := strings.TrimSpace(m.Args())
	if tz == "" {
		tz = "Asia/Kolkata"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		m.Respond("❌ Invalid timezone. Example: <code>Asia/Kolkata</code>, <code>UTC</code>, <code>America/New_York</code>")
		return telegram.EndGroup
	}
	now := time.Now().In(loc)
	m.Respond(fmt.Sprintf("🕒 <b>Time in %s:</b>\n<code>%s</code>", html.EscapeString(tz), now.Format("2006-01-02 03:04:05 PM MST")))
	return telegram.EndGroup
}

func lyricsCmd(m *telegram.NewMessage) error {
	arg := strings.TrimSpace(m.Args())
	parts := strings.SplitN(arg, "-", 2)
	if len(parts) < 2 {
		m.Respond("⚠️ Usage: <code>/lyrics Artist - Song Title</code>")
		return telegram.EndGroup
	}
	artist := strings.TrimSpace(parts[0])
	song := strings.TrimSpace(parts[1])
	var res struct {
		Lyrics string `json:"lyrics"`
	}
	api := fmt.Sprintf("https://api.lyrics.ovh/v1/%s/%s", url.PathEscape(artist), url.PathEscape(song))
	if err := httpGetJSON(api, &res); err != nil || strings.TrimSpace(res.Lyrics) == "" {
		m.Respond("❌ Lyrics not found.")
		return telegram.EndGroup
	}
	lyr := res.Lyrics
	if len(lyr) > 2500 {
		lyr = lyr[:2500] + "\n..."
	}
	m.Respond(fmt.Sprintf("🎶 <b>%s - %s</b>\n\n%s", html.EscapeString(artist), html.EscapeString(song), html.EscapeString(lyr)))
	return telegram.EndGroup
}

func pasteCmd(m *telegram.NewMessage) error {
	text := strings.TrimSpace(m.Args())
	if text == "" && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			text = rep.Text()
		}
	}
	if text == "" {
		m.Respond("⚠️ Provide text or reply to a message with <code>/paste</code>.")
		return telegram.EndGroup
	}
	form := url.Values{}
	form.Set("content", text)
	form.Set("syntax", "text")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.PostForm("https://dpaste.org/api/", form)
	if err != nil || resp.StatusCode >= 400 {
		if resp != nil {
			resp.Body.Close()
		}
		m.Respond("❌ Failed to paste text.")
		return telegram.EndGroup
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	m.Respond(fmt.Sprintf("📋 <b>Pasted:</b> %s", html.EscapeString(strings.TrimSpace(string(b)))))
	return telegram.EndGroup
}

func createQRCmd(m *telegram.NewMessage) error {
	text := strings.TrimSpace(m.Args())
	if text == "" && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			text = rep.Text()
		}
	}
	if text == "" {
		m.Respond("⚠️ Usage: <code>/createqr &lt;text or url&gt;</code>")
		return telegram.EndGroup
	}
	qrURL := "https://api.qrserver.com/v1/create-qr-code/?size=400x400&data=" + url.QueryEscape(text)
	_, err := m.Client.SendMedia(m.ChatID(), qrURL, &telegram.MediaOptions{Caption: "📱 QR Code"})
	if err != nil {
		m.Respond(qrURL)
	}
	return telegram.EndGroup
}

func quizCmd(m *telegram.NewMessage) error {
	var res struct {
		Results []struct {
			Category         string   `json:"category"`
			Question         string   `json:"question"`
			CorrectAnswer    string   `json:"correct_answer"`
			IncorrectAnswers []string `json:"incorrect_answers"`
		} `json:"results"`
	}
	if err := httpGetJSON("https://opentdb.com/api.php?amount=1&type=multiple", &res); err != nil || len(res.Results) == 0 {
		m.Respond("❌ Failed to fetch trivia question.")
		return telegram.EndGroup
	}
	q := res.Results[0]
	opts := append([]string{q.CorrectAnswer}, q.IncorrectAnswers...)
	rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("❓ <b>Trivia (%s)</b>\n\n%s\n\n", html.EscapeString(html.UnescapeString(q.Category)), html.EscapeString(html.UnescapeString(q.Question))))
	for i, o := range opts {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, html.EscapeString(html.UnescapeString(o))))
	}
	sb.WriteString(fmt.Sprintf("\n<tg-spoiler>Answer: <b>%s</b></tg-spoiler>", html.EscapeString(html.UnescapeString(q.CorrectAnswer))))
	m.Respond(sb.String())
	return telegram.EndGroup
}
