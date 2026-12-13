package modules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

func init() {
	AddHelp(
		"🌐 Translate & Media",
		"langmedia_help",
		"<b>🌐 Translator, TTS, Song &amp; Video</b>\n\n"+
			"• <code>/tr &lt;lang&gt; [text]</code> – Translate text (or reply to a message)\n"+
			"• <code>/tts &lt;text&gt;</code> – Convert text to speech audio\n"+
			"• <code>/song &lt;name/link&gt;</code> – Download high quality MP3 audio from YouTube\n"+
			"• <code>/music &lt;name/link&gt;</code> – Same as /song\n"+
			"• <code>/vsong &lt;name/link&gt;</code> – Download MP4 video from YouTube\n"+
			"• <code>/video &lt;name/link&gt;</code> – Same as /vsong\n"+
			"• <code>/stickerid</code> – Get sticker ID of a replied sticker\n"+
			"• <code>/getsticker</code> – Download replied sticker as image",
	)

	RegisterCmd([]string{"tr"}, "command:tr", translateCmd)
	RegisterCmd([]string{"tts"}, "command:tts", ttsCmd)
	RegisterCmd([]string{"song", "music", "saavn"}, "command:(song|music|saavn)", songDownloadCmd("audio"))
	RegisterCmd([]string{"vsong", "video"}, "command:(vsong|video)", songDownloadCmd("video"))
	RegisterCmd([]string{"stickerid"}, "command:stickerid", stickerIDCmd)
	RegisterCmd([]string{"getsticker"}, "command:getsticker", getStickerCmd)
}

func translateCmd(m *telegram.NewMessage) error {
	args := strings.Fields(m.Args())
	dest := "en"
	var text string

	if m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			text = rep.Text()
		}
		if len(args) >= 1 {
			dest = args[0]
		}
	} else {
		if len(args) < 2 {
			m.Respond("⚠️ Usage: <code>/tr &lt;lang&gt; &lt;text&gt;</code> or reply to a message with <code>/tr &lt;lang&gt;</code>")
			return telegram.EndGroup
		}
		dest = args[0]
		text = strings.Join(args[1:], " ")
	}

	if strings.TrimSpace(text) == "" {
		m.Respond("⚠️ No text to translate.")
		return telegram.EndGroup
	}

	apiURL := fmt.Sprintf("https://translate.googleapis.com/translate_a/single?client=gtx&sl=auto&tl=%s&dt=t&q=%s",
		url.QueryEscape(dest), url.QueryEscape(text))
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		m.Respond("❌ Translation failed.")
		return telegram.EndGroup
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	var parsed []any
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed) == 0 {
		m.Respond("❌ Could not parse translation.")
		return telegram.EndGroup
	}
	var out strings.Builder
	if sentences, ok := parsed[0].([]any); ok {
		for _, s := range sentences {
			if pair, ok := s.([]any); ok && len(pair) > 0 {
				if str, ok := pair[0].(string); ok {
					out.WriteString(str)
				}
			}
		}
	}
	if out.Len() == 0 {
		m.Respond("❌ Empty translation result.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🌐 <b>Translated (%s):</b>\n%s", html.EscapeString(dest), html.EscapeString(out.String())))
	return telegram.EndGroup
}

func ttsCmd(m *telegram.NewMessage) error {
	text := strings.TrimSpace(m.Args())
	if text == "" && m.IsReply() {
		if rep, err := m.GetReplyMessage(); err == nil && rep != nil {
			text = rep.Text()
		}
	}
	if text == "" {
		m.Respond("⚠️ Usage: <code>/tts &lt;text&gt;</code>")
		return telegram.EndGroup
	}
	if len(text) > 200 {
		text = text[:200]
	}

	ttsURL := fmt.Sprintf("https://translate.google.com/translate_tts?ie=UTF-8&q=%s&tl=en&client=tw-ob", url.QueryEscape(text))
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(ttsURL)
	if err != nil || resp.StatusCode >= 400 {
		if resp != nil {
			resp.Body.Close()
		}
		m.Respond("❌ TTS generation failed.")
		return telegram.EndGroup
	}
	defer resp.Body.Close()

	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("tts_%d.mp3", time.Now().UnixNano()))
	f, err := os.Create(tmpFile)
	if err != nil {
		m.Respond("❌ Failed to save TTS audio.")
		return telegram.EndGroup
	}
	_, _ = io.Copy(f, io.LimitReader(resp.Body, 2<<20))
	f.Close()
	defer os.Remove(tmpFile)

	_, err = m.Client.SendMedia(m.ChatID(), tmpFile, &telegram.MediaOptions{
		Caption: "🗣️ TTS Audio",
	})
	if err != nil {
		m.Respond("❌ Failed to send TTS audio.")
	}
	return telegram.EndGroup
}

var (
	ytIDRegex        = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)
	ytURLIDRegex     = regexp.MustCompile(`(?:youtube\.com\/(?:[^\/]+\/.+\/|(?:v|e(?:mbed)?)\/|shorts\/|.*[?&]v=)|youtu\.be\/)([^"&?\/\s]{11})`)
	ytUnsafeTitleRe  = regexp.MustCompile(`[\\/*?:"<>|]`)
)

func getSongAPIURL() string {
	u := strings.TrimRight(os.Getenv("API_URL"), "/")
	if u == "" {
		u = "http://web.riteshyt.in"
	}
	return u
}

func getSongAPIKey() string {
	k := strings.TrimSpace(os.Getenv("API_KEY"))
	if k == "" {
		k = "riteshpermanent_6e2e564b3b37175d82acfce7"
	}
	return k
}

func ytCleanLink(link string) string {
	link = strings.TrimSpace(link)
	if i := strings.Index(link, "&"); i != -1 {
		link = link[:i]
	}
	if i := strings.Index(link, "?si="); i != -1 {
		link = link[:i]
	}
	if i := strings.Index(link, "&si="); i != -1 {
		link = link[:i]
	}
	return link
}

func ytExtractVidID(query string) string {
	query = strings.TrimSpace(query)
	if ytIDRegex.MatchString(query) {
		return query
	}
	if m := ytURLIDRegex.FindStringSubmatch(query); len(m) > 1 {
		return m[1]
	}
	return ""
}

func ytSearchSeed(query string) (string, string) {
	payload := map[string]interface{}{
		"context": map[string]interface{}{
			"client": map[string]interface{}{
				"clientName":    "WEB",
				"clientVersion": "2.20240101.00.00",
				"hl":            "en",
				"gl":            "US",
			},
		},
		"query": query,
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://www.youtube.com/youtubei/v1/search", bytes.NewReader(raw))
	if err != nil {
		return "", ""
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != 200 {
		if resp != nil {
			resp.Body.Close()
		}
		return "", ""
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", ""
	}
	contents, _ := data["contents"].(map[string]interface{})
	twoCol, _ := contents["twoColumnSearchResultsRenderer"].(map[string]interface{})
	primary, _ := twoCol["primaryContents"].(map[string]interface{})
	secList, _ := primary["sectionListRenderer"].(map[string]interface{})
	sections, _ := secList["contents"].([]interface{})
	for _, s := range sections {
		sec, _ := s.(map[string]interface{})
		ir, _ := sec["itemSectionRenderer"].(map[string]interface{})
		items, _ := ir["contents"].([]interface{})
		for _, it := range items {
			item, _ := it.(map[string]interface{})
			v, _ := item["videoRenderer"].(map[string]interface{})
			if v == nil {
				continue
			}
			vid, _ := v["videoId"].(string)
			if vid != "" {
				title := "Unknown Title"
				if tObj, ok := v["title"].(map[string]interface{}); ok {
					if runs, ok := tObj["runs"].([]interface{}); ok && len(runs) > 0 {
						if r0, ok := runs[0].(map[string]interface{}); ok {
							if txt, ok := r0["text"].(string); ok && txt != "" {
								title = txt
							}
						}
					}
				}
				return vid, title
			}
		}
	}
	return "", ""
}

func ytFetchDetails(query string) (title, durationMin string, durationSec int, thumbURL, vidID string) {
	clean := ytCleanLink(query)
	apiURL := getSongAPIURL()
	apiKey := getSongAPIKey()

	params := url.Values{}
	params.Set("link", clean)
	if apiKey != "" {
		params.Set("api_key", apiKey)
	}

	var apiRes struct {
		Title       string `json:"title"`
		DurationMin string `json:"duration_min"`
		DurationSec int    `json:"duration_sec"`
		Thumbnail   string `json:"thumbnail"`
		VidID       string `json:"vidid"`
	}
	if err := httpGetJSON(apiURL+"/details?"+params.Encode(), &apiRes); err == nil && (apiRes.VidID != "" || ytExtractVidID(clean) != "") {
		title = apiRes.Title
		if title == "" {
			title = "Unknown Title"
		}
		durationMin = apiRes.DurationMin
		if durationMin == "" {
			durationMin = "00:00"
		}
		durationSec = apiRes.DurationSec
		thumbURL = apiRes.Thumbnail
		vidID = apiRes.VidID
		if vidID == "" {
			vidID = ytExtractVidID(clean)
		}
		return
	}

	if id := ytExtractVidID(clean); id != "" {
		return "YouTube Media", "00:00", 0, fmt.Sprintf("https://img.youtube.com/vi/%s/hqdefault.jpg", id), id
	}
	if id, t := ytSearchSeed(clean); id != "" {
		if t == "" {
			t = "Unknown Title"
		}
		return t, "00:00", 0, fmt.Sprintf("https://img.youtube.com/vi/%s/hqdefault.jpg", id), id
	}
	return "", "", 0, "", ""
}

func downloadToFile(dlURL, outPath string) bool {
	client := &http.Client{Timeout: 180 * time.Second}
	resp, err := client.Get(dlURL)
	if err != nil || resp.StatusCode != 200 {
		if resp != nil {
			resp.Body.Close()
		}
		return false
	}
	defer resp.Body.Close()

	f, err := os.Create(outPath)
	if err != nil {
		return false
	}
	_, copyErr := io.Copy(f, io.LimitReader(resp.Body, 100<<20))
	f.Close()
	if copyErr != nil {
		_ = os.Remove(outPath)
		return false
	}
	if st, err := os.Stat(outPath); err != nil || st.Size() == 0 {
		_ = os.Remove(outPath)
		return false
	}
	return true
}

func ytDownloadMedia(query, dlType, vidID, title string) string {
	vid := vidID
	if vid == "" {
		vid = ytExtractVidID(query)
	}
	if vid == "" {
		vid = query
	}
	ext := "mp3"
	if dlType == "video" {
		ext = "mp4"
	}
	safeTitle := strings.TrimSpace(ytUnsafeTitleRe.ReplaceAllString(title, ""))
	if len(safeTitle) > 50 {
		safeTitle = safeTitle[:50]
	}
	if safeTitle == "" {
		safeTitle = vid
	}
	dlDir := filepath.Join(os.TempDir(), "bot_downloads")
	_ = os.MkdirAll(dlDir, 0755)
	outPath := filepath.Join(dlDir, fmt.Sprintf("%s_%d.%s", safeTitle, time.Now().UnixNano(), ext))

	apiURL := getSongAPIURL()
	apiKey := getSongAPIKey()
	safeQuery := url.QueryEscape(vid)

	var candidates []string
	if apiKey != "" {
		candidates = append(candidates, fmt.Sprintf("%s/downloads/%s/%s.%s", apiURL, apiKey, safeQuery, ext))
		candidates = append(candidates, fmt.Sprintf("%s/downloads/stream?query=%s&dl_type=%s&api_key=%s", apiURL, safeQuery, dlType, apiKey))
		candidates = append(candidates, fmt.Sprintf("%s/download?query=%s&dl_type=%s&api_key=%s", apiURL, safeQuery, dlType, apiKey))
	} else {
		candidates = append(candidates, fmt.Sprintf("%s/downloads/stream?query=%s&dl_type=%s", apiURL, safeQuery, dlType))
		candidates = append(candidates, fmt.Sprintf("%s/download?query=%s&dl_type=%s", apiURL, safeQuery, dlType))
	}

	for _, u := range candidates {
		if downloadToFile(u, outPath) {
			return outPath
		}
	}

	// Fallback to local yt-dlp
	targetLink := "https://www.youtube.com/watch?v=" + vid
	var cmd *exec.Cmd
	if dlType == "video" {
		cmd = exec.Command("yt-dlp", "-f", "bestvideo[ext=mp4]+bestaudio[ext=m4a]/best[ext=mp4]/best", "--no-warnings", "-o", outPath, targetLink)
	} else {
		tmpl := strings.TrimSuffix(outPath, ".mp3") + ".%(ext)s"
		cmd = exec.Command("yt-dlp", "-f", "bestaudio/best", "-x", "--audio-format", "mp3", "--audio-quality", "192K", "--no-warnings", "-o", tmpl, targetLink)
	}
	if err := cmd.Run(); err == nil {
		if st, err := os.Stat(outPath); err == nil && st.Size() > 0 {
			return outPath
		}
	}
	return ""
}

func songDownloadCmd(dlType string) func(*telegram.NewMessage) error {
	return func(m *telegram.NewMessage) error {
		query := strings.TrimSpace(m.Args())
		if query == "" {
			if dlType == "video" {
				m.Respond("❌ Usage: <code>/video [video name or YouTube link]</code>")
			} else {
				m.Respond("❌ Usage: <code>/song [song name or YouTube link]</code>")
			}
			return telegram.EndGroup
		}

		label := "song"
		if dlType == "video" {
			label = "video"
		}
		statusMsg, _ := m.Respond(fmt.Sprintf("🔎 Searching YouTube for your %s...", label))

		title, durationMin, _, thumbURL, vidID := ytFetchDetails(query)
		if vidID == "" {
			if statusMsg != nil {
				_, _ = statusMsg.Edit(fmt.Sprintf("❌ Could not find the requested %s on YouTube.", label))
			} else {
				m.Respond(fmt.Sprintf("❌ Could not find the requested %s on YouTube.", label))
			}
			return telegram.EndGroup
		}

		if statusMsg != nil {
			_, _ = statusMsg.Edit(fmt.Sprintf("📥 Downloading: <b>%s</b>...", html.EscapeString(title)))
		}

		filePath := ytDownloadMedia(query, dlType, vidID, title)
		if filePath == "" {
			if statusMsg != nil {
				_, _ = statusMsg.Edit(fmt.Sprintf("❌ Failed to download %s. Please try again later.", label))
			}
			return telegram.EndGroup
		}
		defer os.Remove(filePath)

		var thumbPath string
		if thumbURL != "" {
			tp := filepath.Join(os.TempDir(), fmt.Sprintf("%s_%d_thumb.jpg", vidID, time.Now().UnixNano()))
			if downloadToFile(thumbURL, tp) {
				thumbPath = tp
				defer os.Remove(tp)
			}
		}

		emoji := "🎵"
		if dlType == "video" {
			emoji = "🎬"
		}
		requester := "User"
		if m.Sender != nil {
			requester = MentionUser(m.Sender, m.SenderID())
		}
		caption := fmt.Sprintf(
			"%s <b>%s</b>\n\n⏳ <b>Duration:</b> <code>%s</code>\n🔗 <b>YouTube:</b> <a href=\"https://www.youtube.com/watch?v=%s\">Watch on YouTube</a>\n👤 <b>Requested by:</b> %s",
			emoji,
			html.EscapeString(title),
			html.EscapeString(durationMin),
			html.EscapeString(vidID),
			requester,
		)

		if statusMsg != nil {
			_, _ = statusMsg.Edit(fmt.Sprintf("📤 Uploading %s to Telegram...", label))
		}

		opts := &telegram.MediaOptions{
			Caption: caption,
		}
		if thumbPath != "" {
			opts.Thumb = thumbPath
		}

		if _, err := m.Client.SendMedia(m.ChatID(), filePath, opts); err != nil {
			if statusMsg != nil {
				_, _ = statusMsg.Edit(fmt.Sprintf("❌ Failed to send %s: <code>%s</code>", label, html.EscapeString(err.Error())))
			}
			return telegram.EndGroup
		}

		if statusMsg != nil {
			_, _ = statusMsg.Delete()
		}
		return telegram.EndGroup
	}
}

func stickerIDCmd(m *telegram.NewMessage) error {
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a sticker to get its ID.")
		return telegram.EndGroup
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Sticker() == nil {
		m.Respond("❌ That's not a sticker.")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🎭 <b>Sticker ID:</b> <code>%d</code>", rep.Sticker().ID))
	return telegram.EndGroup
}

func getStickerCmd(m *telegram.NewMessage) error {
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a sticker to download it.")
		return telegram.EndGroup
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Sticker() == nil {
		m.Respond("❌ That's not a sticker.")
		return telegram.EndGroup
	}
	tmpPath := filepath.Join(os.TempDir(), fmt.Sprintf("sticker_%d.png", time.Now().UnixNano()))
	downloaded, err := rep.Download(&telegram.DownloadOptions{FileName: tmpPath})
	if err != nil {
		m.Respond("❌ Failed to download sticker.")
		return telegram.EndGroup
	}
	defer os.Remove(downloaded)
	_, err = m.Client.SendMedia(m.ChatID(), downloaded, &telegram.MediaOptions{Caption: "🖼️ Sticker file"})
	if err != nil {
		m.Respond("❌ Failed to send sticker file.")
	}
	return telegram.EndGroup
}
