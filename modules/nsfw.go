package modules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/config/helpers"
	"main/database"
)

const (
	hfNSFWAPI        = "https://nexacoders-nexa-api.hf.space/scan"
	api4aiNSFWURL    = "https://demo.api4ai.cloud/nsfw/v1/results"
	api4aiNSFWKey    = "a4a-p3htHPSXFeCnvAZ21nLkRtRPGUFFTaJV"
	pornDeleteThresh = 8.0
)

func init() {
	AddHelp(
		"🔞 NSFW Shield",
		"nsfw_help",
		"<b>🔞 AI NSFW Detection</b>\n\n"+
			"• <code>/scan</code> – Scan replied image/video/GIF/sticker\n"+
			"• <code>/nsfw &lt;enable/disable&gt;</code> – Toggle auto NSFW scan in group\n"+
			"• <code>/nsfwmsg &lt;enable/disable&gt;</code> – Toggle NSFW removal alert\n"+
			"• <code>/nsfwadmin &lt;on/off&gt;</code> – Toggle scanning admins too\n"+
			"• <code>/nsfwstats</code> – View group NSFW security status\n"+
			"• <code>/nsfwfree &lt;user&gt;</code> – Exempt a user from NSFW scan\n"+
			"• <code>/nsfwunfree &lt;user&gt;</code> – Remove user exemption\n"+
			"• <code>/nsfwlist</code> – List NSFW-exempt users\n"+
			"• <code>/nsfwunfeeall</code> – Clear all NSFW-exempt users\n"+
			"• <code>/marknsfw</code> / <code>/marksfw</code> – Override media verdict (Sudo)",
	)

	RegisterCmd([]string{"nsfw"}, "command:nsfw", nsfwToggleCmd)
	RegisterCmd([]string{"nsfwmsg"}, "command:nsfwmsg", nsfwMsgToggleCmd)
	RegisterCmd([]string{"nsfwadmin"}, "command:nsfwadmin", nsfwAdminToggleCmd)
	RegisterCmd([]string{"nsfwstats"}, "command:nsfwstats", nsfwStatsCmd)
	RegisterCmd([]string{"scan"}, "command:scan", scanMediaCmd)
	RegisterCmd([]string{"marknsfw"}, "command:marknsfw", markNSFWCmd(false))
	RegisterCmd([]string{"marksfw"}, "command:marksfw", markNSFWCmd(true))
	RegisterCmd([]string{"nsfwfree"}, "command:nsfwfree", nsfwFreeCmd)
	RegisterCmd([]string{"nsfwunfree"}, "command:nsfwunfree", nsfwUnfreeCmd)
	RegisterCmd([]string{"nsfwlist"}, "command:nsfwlist", nsfwListFreeCmd)
	RegisterCmd([]string{"nsfwunfeeall", "nsfwunfreeall"}, "command:(nsfwunfeeall|nsfwunfreeall)", nsfwUnfreeAllCmd)
}

func isSafeNSFW(porn, hentai, sexy, api4aiScore float64) bool {
	if porn >= pornDeleteThresh {
		return false
	}
	if hentai >= 25.0 {
		return false
	}
	if sexy >= 45.0 {
		return false
	}
	if (porn + hentai + sexy) >= 35.0 {
		return false
	}
	if api4aiScore >= 40.0 {
		return false
	}
	return true
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func getMediaUniqueKey(m *telegram.NewMessage) (string, bool) {
	switch {
	case m.Photo() != nil:
		return fmt.Sprintf("photo_%d", m.Photo().ID), false
	case m.Sticker() != nil:
		return fmt.Sprintf("sticker_%d", m.Sticker().ID), true
	case m.Animation() != nil:
		return fmt.Sprintf("anim_%d", m.Animation().ID), true
	case m.Video() != nil:
		return fmt.Sprintf("video_%d", m.Video().ID), true
	}
	return "", false
}

func postMultipartFile(urlStr, fieldName, filePath string, headers map[string]string) ([]byte, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(fieldName, filepath.Base(filePath))
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, err
	}
	writer.Close()

	req, err := http.NewRequest("POST", urlStr, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 2<<20))
}

func scanHFEngine(imgPath string) (database.NSFWScores, bool, error) {
	raw, err := postMultipartFile(hfNSFWAPI, "file", imgPath, nil)
	if err != nil {
		return database.NSFWScores{}, true, err
	}
	var res struct {
		Scores struct {
			Porn     float64 `json:"porn"`
			Hentai   float64 `json:"hentai"`
			Sexy     float64 `json:"sexy"`
			Neutral  float64 `json:"neutral"`
			Drawings float64 `json:"drawings"`
		} `json:"scores"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return database.NSFWScores{}, true, err
	}
	sc := database.NSFWScores{
		Porn:     round2(res.Scores.Porn * 100),
		Hentai:   round2(res.Scores.Hentai * 100),
		Sexy:     round2(res.Scores.Sexy * 100),
		Neutral:  round2(res.Scores.Neutral * 100),
		Drawings: round2(res.Scores.Drawings * 100),
	}
	return sc, isSafeNSFW(sc.Porn, sc.Hentai, sc.Sexy, 0), nil
}

func scanAPI4AIEngine(imgPath string) (database.NSFWScores, bool, error) {
	raw, err := postMultipartFile(api4aiNSFWURL, "image", imgPath, map[string]string{"A4AI-KEY": api4aiNSFWKey})
	if err != nil {
		return database.NSFWScores{}, true, err
	}
	var res struct {
		Results []struct {
			Entities []struct {
				Classes map[string]float64 `json:"classes"`
			} `json:"entities"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &res); err != nil || len(res.Results) == 0 || len(res.Results[0].Entities) == 0 {
		return database.NSFWScores{}, true, fmt.Errorf("empty api4ai response")
	}
	cl := res.Results[0].Entities[0].Classes
	nsfwScore := round2(cl["nsfw"] * 100)
	pornScore := round2(cl["porn"] * 100)
	if pornScore == 0 && nsfwScore > 0 {
		pornScore = nsfwScore
	}
	sc := database.NSFWScores{
		Porn:     pornScore,
		Hentai:   round2(cl["hentai"] * 100),
		Sexy:     round2(cl["sexual"] * 100),
		Neutral:  round2(cl["neutral"] * 100),
		Drawings: round2(cl["drawing"] * 100),
	}
	return sc, isSafeNSFW(sc.Porn, sc.Hentai, sc.Sexy, nsfwScore), nil
}

func scanSingleImage(imgPath string) (database.NSFWScores, bool, error) {
	var wg sync.WaitGroup
	var hfScores, a4Scores database.NSFWScores
	var hfSFW, a4SFW bool
	var hfErr, a4Err error

	wg.Add(2)
	go func() {
		defer wg.Done()
		hfScores, hfSFW, hfErr = scanHFEngine(imgPath)
	}()
	go func() {
		defer wg.Done()
		a4Scores, a4SFW, a4Err = scanAPI4AIEngine(imgPath)
	}()
	wg.Wait()

	if hfErr != nil && a4Err != nil {
		return database.NSFWScores{}, true, fmt.Errorf("all NSFW engines failed")
	}

	combined := database.NSFWScores{
		Porn:     math.Max(hfScores.Porn, a4Scores.Porn),
		Hentai:   math.Max(hfScores.Hentai, a4Scores.Hentai),
		Sexy:     math.Max(hfScores.Sexy, a4Scores.Sexy),
		Neutral:  math.Max(hfScores.Neutral, a4Scores.Neutral),
		Drawings: math.Max(hfScores.Drawings, a4Scores.Drawings),
	}
	sfw := true
	if hfErr == nil && !hfSFW {
		sfw = false
	}
	if a4Err == nil && !a4SFW {
		sfw = false
	}
	if !isSafeNSFW(combined.Porn, combined.Hentai, combined.Sexy, 0) {
		sfw = false
	}
	return combined, sfw, nil
}

func scanMediaMessage(m *telegram.NewMessage) (database.NSFWCacheDoc, error) {
	mediaID, needsFrame := getMediaUniqueKey(m)
	if mediaID == "" {
		return database.NSFWCacheDoc{}, fmt.Errorf("unsupported media type")
	}
	cacheKey := "v2_" + mediaID
	if cached, ok := database.GetNSFWCache(cacheKey); ok {
		return cached, nil
	}

	tmpRaw := filepath.Join(os.TempDir(), fmt.Sprintf("nsfw_%s_%d", mediaID, time.Now().UnixNano()))
	downloaded, err := m.Download(&telegram.DownloadOptions{FileName: tmpRaw})
	if err != nil {
		return database.NSFWCacheDoc{}, fmt.Errorf("download failed: %w", err)
	}
	defer os.Remove(downloaded)

	var framePaths []string
	lower := strings.ToLower(downloaded)
	if needsFrame && !strings.HasSuffix(lower, ".tgs") {
		if strings.HasSuffix(lower, ".webp") {
			jpgPath := downloaded + ".jpg"
			cmd := exec.Command("ffmpeg", "-y", "-i", downloaded, "-frames:v", "1", "-q:v", "2", jpgPath)
			if err := cmd.Run(); err == nil {
				if _, statErr := os.Stat(jpgPath); statErr == nil {
					framePaths = append(framePaths, jpgPath)
					defer os.Remove(jpgPath)
				}
			}
		} else {
			pattern := downloaded + "_frame_%d.jpg"
			cmd := exec.Command("ffmpeg", "-y", "-i", downloaded, "-vf", "fps=1/2", "-frames:v", "3", "-q:v", "3", pattern)
			_ = cmd.Run()
			for i := 1; i <= 3; i++ {
				fp := fmt.Sprintf("%s_frame_%d.jpg", downloaded, i)
				if _, statErr := os.Stat(fp); statErr == nil {
					framePaths = append(framePaths, fp)
					defer os.Remove(fp)
				}
			}
		}
	}
	if len(framePaths) == 0 {
		framePaths = append(framePaths, downloaded)
	}

	var bestCombined database.NSFWScores
	overallSFW := true
	anySuccess := false
	for _, fp := range framePaths {
		combined, sfw, scanErr := scanSingleImage(fp)
		if scanErr != nil {
			continue
		}
		anySuccess = true
		if combined.Porn >= bestCombined.Porn {
			bestCombined = combined
		}
		if !sfw {
			overallSFW = false
			bestCombined = combined
			break
		}
	}
	if !anySuccess {
		return database.NSFWCacheDoc{}, fmt.Errorf("all NSFW engines failed")
	}

	doc := database.NSFWCacheDoc{MediaID: mediaID, Results: bestCombined, SFW: overallSFW}
	_ = database.SaveNSFWCache(database.NSFWCacheDoc{MediaID: cacheKey, Results: bestCombined, SFW: overallSFW})
	return doc, nil
}

func nsfwToggleCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "enable", "on":
		_ = database.SetNSFWGroupBool(m.ChatID(), "toggle_scan", true)
		m.Respond("✔️ <b>NSFW Protection Enabled</b>")
	case "disable", "off":
		_ = database.SetNSFWGroupBool(m.ChatID(), "toggle_scan", false)
		m.Respond("🛑 <b>NSFW Protection Disabled</b>")
	default:
		m.Respond("❗ <b>Usage:</b>\n<code>/nsfw enable</code> – Turn ON NSFW scan\n<code>/nsfw disable</code> – Turn OFF NSFW scan")
	}
	return telegram.EndGroup
}

func nsfwMsgToggleCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "enable", "on":
		_ = database.SetNSFWGroupBool(m.ChatID(), "toggle_notify", true)
		m.Respond("🔔 <b>NSFW Notification Enabled</b>")
	case "disable", "off":
		_ = database.SetNSFWGroupBool(m.ChatID(), "toggle_notify", false)
		m.Respond("🔕 <b>NSFW Notification Disabled</b>")
	default:
		m.Respond("❗ <b>Usage:</b>\n<code>/nsfwmsg enable</code> – NSFW alert ON\n<code>/nsfwmsg disable</code> – NSFW alert OFF")
	}
	return telegram.EndGroup
}

func nsfwAdminToggleCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	switch arg {
	case "on", "enable":
		_ = database.SetNSFWGroupBool(m.ChatID(), "scan_admins", true)
		m.Respond("🔞 <b>NSFW Scan for Admins: ENABLED</b>")
	case "off", "disable":
		_ = database.SetNSFWGroupBool(m.ChatID(), "scan_admins", false)
		m.Respond("🛡️ <b>NSFW Scan for Admins: DISABLED</b>")
	default:
		m.Respond("❗ <b>Usage:</b>\n<code>/nsfwadmin on</code> – Scan admins too\n<code>/nsfwadmin off</code> – Skip admins")
	}
	return telegram.EndGroup
}

func nsfwStatsCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cfg := database.GetNSFWGroupConfig(m.ChatID())
	icon := func(v bool) string {
		if v {
			return "✅"
		}
		return "❌"
	}
	m.Respond(fmt.Sprintf(
		"⚙️ <b>Group NSFW Security Status</b>\n\n"+
			"🔍 NSFW Scan   : %s\n"+
			"📢 NSFW Alert  : %s\n"+
			"👑 Scan Admins : %s\n"+
			"🔖 Exempt Users: <b>%d</b>",
		icon(cfg.ToggleScan), icon(cfg.ToggleNotify), icon(cfg.ScanAdmins), len(cfg.FreeUsers),
	))
	return telegram.EndGroup
}

func scanMediaCmd(m *telegram.NewMessage) error {
	if !m.IsReply() {
		m.Respond("⚠️ Reply to a media (image, video, GIF, sticker).")
		return telegram.EndGroup
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil {
		return telegram.EndGroup
	}
	doc, err := scanMediaMessage(rep)
	if err != nil {
		m.Respond(fmt.Sprintf("❌ Error: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	header := "<b>✅ The Content Is Safe.</b>"
	if !doc.SFW {
		header = "<b>NSFW DETECTED 🔞</b>"
	}
	m.Respond(fmt.Sprintf(
		"%s\n\n<b>Details:</b>\n"+
			"Drawings: %.2f%%\n"+
			"Neutral: %.2f%%\n"+
			"Porn: %.2f%%\n"+
			"Hentai: %.2f%%\n"+
			"Sexy: %.2f%%",
		header, doc.Results.Drawings, doc.Results.Neutral, doc.Results.Porn, doc.Results.Hentai, doc.Results.Sexy,
	))
	return telegram.EndGroup
}

func markNSFWCmd(sfw bool) func(*telegram.NewMessage) error {
	return func(m *telegram.NewMessage) error {
		if !IsOwnerOrSudo(m.SenderID()) {
			return telegram.EndGroup
		}
		if !m.IsReply() {
			m.Respond("⚠️ Reply to a media message.")
			return telegram.EndGroup
		}
		rep, err := m.GetReplyMessage()
		if err != nil || rep == nil {
			return telegram.EndGroup
		}
		mediaID, _ := getMediaUniqueKey(rep)
		if mediaID == "" {
			m.Respond("❌ No supported media found.")
			return telegram.EndGroup
		}
		_ = database.SetNSFWOverride(mediaID, sfw)
		_ = database.SetNSFWOverride("v2_"+mediaID, sfw)
		if sfw {
			m.Respond("🟢 Marked as SFW.")
		} else {
			m.Respond("🔞 Marked as NSFW.")
		}
		return telegram.EndGroup
	}
}

func nsfwFreeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	uid, uobj, _ := ExtractUserAndReason(m)
	if uid == 0 {
		m.Respond("📝 Usage: <code>/nsfwfree @username</code> or reply to a user.")
		return telegram.EndGroup
	}
	_ = database.AddNSFWFreeUser(m.ChatID(), uid)
	m.Respond(fmt.Sprintf("🔖 %s is now approved and ignored from NSFW scanning.", MentionUser(uobj, uid)))
	return telegram.EndGroup
}

func nsfwUnfreeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	uid, uobj, _ := ExtractUserAndReason(m)
	if uid == 0 {
		m.Respond("📝 Usage: <code>/nsfwunfree @username</code> or reply to a user.")
		return telegram.EndGroup
	}
	_ = database.RemoveNSFWFreeUser(m.ChatID(), uid)
	m.Respond(fmt.Sprintf("🔖 %s will now be scanned normally again.", MentionUser(uobj, uid)))
	return telegram.EndGroup
}

func nsfwListFreeCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	cfg := database.GetNSFWGroupConfig(m.ChatID())
	if len(cfg.FreeUsers) == 0 {
		m.Respond("📌 No NSFW-approved users in this group.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString("<b>📌 NSFW Approved Users:</b>\n\n")
	for _, uid := range cfg.FreeUsers {
		u, _ := m.Client.GetUser(uid)
		sb.WriteString(fmt.Sprintf("• %s (<code>%d</code>)\n", MentionUser(u, uid), uid))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func nsfwUnfreeAllCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.ClearNSFWFreeUsers(m.ChatID())
	m.Respond("🗑️ All NSFW-approved users have been removed.")
	return telegram.EndGroup
}

func handleNSFWMedia(m *telegram.NewMessage) error {
	if m.IsPrivate() || m.Sender == nil {
		return nil
	}
	mediaID, _ := getMediaUniqueKey(m)
	if mediaID == "" {
		return nil
	}
	cfg := database.GetNSFWGroupConfig(m.ChatID())
	if !cfg.ToggleScan {
		return nil
	}
	if slices.Contains(cfg.FreeUsers, m.SenderID()) || IsElevatedAny(m.SenderID()) {
		return nil
	}
	if !cfg.ScanAdmins {
		if isAdm, err := helpers.IsChatAdmin(m.Client, m.ChatID(), m.SenderID()); err == nil && isAdm {
			return nil
		}
	}

	doc, err := scanMediaMessage(m)
	if err != nil || doc.SFW {
		return nil
	}

	if _, delErr := m.Delete(); delErr != nil {
		_ = database.SetNSFWGroupBool(m.ChatID(), "toggle_scan", false)
		_, _ = m.Respond("⚠️ I can't delete messages here. NSFW scanning disabled.")
		return telegram.EndGroup
	}

	if cfg.ToggleNotify {
		warnMsg, wErr := m.Respond(fmt.Sprintf("🔞 NSFW content detected & removed, %s!", MentionUser(m.Sender, m.SenderID())))
		if wErr == nil && warnMsg != nil {
			go func(msg *telegram.NewMessage) {
				time.Sleep(10 * time.Second)
				_, _ = msg.Delete()
			}(warnMsg)
		}
	}

	if config.LoggerId != 0 {
		chatTitle := strconv.FormatInt(m.ChatID(), 10)
		if m.Channel != nil && m.Channel.Title != "" {
			chatTitle = html.EscapeString(m.Channel.Title)
		}
		_, _ = m.Client.SendMessage(config.LoggerId, fmt.Sprintf(
			"<b>NSFW DETECTED 🔞</b>\n\n<b>User:</b> %s (<code>%d</code>)\n<b>Chat:</b> %s (<code>%d</code>)\n<b>Porn Score:</b> %.2f%%",
			MentionUser(m.Sender, m.SenderID()), m.SenderID(), chatTitle, m.ChatID(), doc.Results.Porn,
		))
	}
	return telegram.EndGroup
}
